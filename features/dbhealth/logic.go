package dbhealth

import (
	"encoding/json"
	"fmt"
	"math"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
)

// BucketOf geeft de uurbucket (UTC) van t, bv. "2026-12-07T13".
func BucketOf(t time.Time) string { return t.UTC().Format(BucketLayout) }

// NextBucket geeft de bucket een uur later; een ongeldige bucket geeft "".
func NextBucket(b string) string {
	t, err := time.Parse(BucketLayout, b)
	if err != nil {
		return ""
	}
	return BucketOf(t.Add(time.Hour))
}

// IsExpired zegt of een meting van tijd `at` strikt ouder is dan Retention.
func IsExpired(at, now time.Time) bool { return now.Sub(at) > Retention }

// Collectable zegt of een cluster met deze status gemeten wordt (RUNNING, DEGRADED, STOPPED).
func Collectable(status string) bool {
	switch status {
	case dbclusters.StatusRunning, dbclusters.StatusDegraded, dbclusters.StatusStopped:
		return true
	}
	return false
}

// HostOf geeft het adres zonder prefixlengte: "10.0.0.5/24" geeft "10.0.0.5".
func HostOf(ip string) string {
	h, _, _ := strings.Cut(strings.TrimSpace(ip), "/")
	return h
}

// FindContainer zoekt de container met id vmid.
func FindContainer(cs []hosts.Container, vmid int) (hosts.Container, bool) {
	for _, c := range cs {
		if c.ID == int64(vmid) {
			return c, true
		}
	}
	return hosts.Container{}, false
}

// LatestPerNode geeft per NodeID de meting met de grootste At (bij gelijk: de latere in de lijst).
func LatestPerNode(samples []Sample) map[int64]Sample {
	out := map[int64]Sample{}
	for _, s := range samples {
		if old, ok := out[s.NodeID]; !ok || !s.At.Before(old.At) {
			out[s.NodeID] = s
		}
	}
	return out
}

// NodeStateFor bepaalt de nodestatus. p.PVEErr geeft NodeUnknown (altijd eerst). p.Container.Status != "running" geeft
// NodeDown. Draait de container: NodeUp alleen als masterReachable én alive, anders NodeUnhealthy.
// Neem over uit referentie/fosyxdbm/features/health/logic.go: NodeState; pas aan aan NodeProbe.
func NodeStateFor(p NodeProbe, masterReachable, alive bool) string {
	if p.PVEErr {
		return NodeUnknown
	}
	if p.Container.Status != "running" {
		return NodeDown
	}
	if masterReachable && alive {
		return NodeUp
	}
	return NodeUnhealthy
}

// DeriveClusterStatus leidt de clusterstatus af uit de nodestatussen. Is current niet Collectable of zijn er geen
// states: current. Alle states DOWN: dbclusters.StatusStopped. Anders minstens één DOWN of UNHEALTHY: StatusDegraded.
// Anders minstens één UNKNOWN: current (ongewijzigd). Anders StatusRunning. (Of de overgang mag, beslist ApplyClusterStatus.)
func DeriveClusterStatus(current string, states []string) string {
	if !Collectable(current) || len(states) == 0 {
		return current
	}
	allDown := true
	anyDown := false
	anyUnknown := false
	for _, s := range states {
		switch s {
		case NodeDown:
			anyDown = true
		case NodeUnhealthy:
			anyDown = true
			allDown = false
		case NodeUnknown:
			anyUnknown = true
			allDown = false
		default:
			allDown = false
		}
	}
	if allDown {
		return dbclusters.StatusStopped
	}
	if anyDown {
		return dbclusters.StatusDegraded
	}
	if anyUnknown {
		return current
	}
	return dbclusters.StatusRunning
}

// ParseTserverStats leest het antwoord van GET /api/v1/tablet-servers: per host (zonder poort) Alive en Leaders.
func ParseTserverStats(body []byte) (map[string]TserverStat, error) {
	var raw map[string]map[string]struct {
		Status string `json:"status"`
		User   int    `json:"user_tablets_leaders"`
		System int    `json:"system_tablets_leaders"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse tablet servers: %w", err)
	}
	out := map[string]TserverStat{}
	for _, group := range raw {
		for addr, v := range group {
			host, _, err := net.SplitHostPort(addr)
			if err != nil {
				host = addr
			}
			out[host] = TserverStat{Alive: v.Status == "ALIVE", Leaders: v.User + v.System}
		}
	}
	return out, nil
}

// ParseMasterRoles leest GET /api/v1/masters en geeft per host (zonder poort) de rol LEADER of FOLLOWER.
// Neem over uit referentie/fosyxdbm/features/health/logic.go: ParseMasterRoles.
func ParseMasterRoles(body []byte) (map[string]string, error) {
	var resp struct {
		Masters []struct {
			Registration struct {
				PrivateRPCAddresses []struct {
					Host string `json:"host"`
				} `json:"private_rpc_addresses"`
			} `json:"registration"`
			Role string `json:"role"`
		} `json:"masters"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	roles := make(map[string]string)
	for _, m := range resp.Masters {
		for _, a := range m.Registration.PrivateRPCAddresses {
			if a.Host == "" {
				continue
			}
			roles[a.Host] = m.Role
		}
	}
	return roles, nil
}

// ParseTabletCount telt de entiteiten met "type":"tablet" in de tserver-metrics (JSON-lijst).
// Neem over uit referentie/fosyxdbm/features/health/logic.go: ParseTabletCount.
func ParseTabletCount(body []byte) (int, error) {
	var items []map[string]any
	if err := json.Unmarshal(body, &items); err != nil {
		return 0, err
	}
	n := 0
	for _, it := range items {
		if t, ok := it["type"].(string); ok && t == "tablet" {
			n++
		}
	}
	return n, nil
}

// NewSample maakt een Sample uit de invoer: Bucket = BucketOf(At); CPU = in.Container.CPUPct begrensd op 0..100 en op
// één decimaal afgerond; MemUsed/MemMax = Container.MemUsed/MemTotal, DiskUsed/DiskMax = Container.DiskUsed/DiskTotal
// (als int64); Status = in.State, MasterRole = in.Role, Leaders, Tablets, TenantID, ClusterID, NodeID, At uit in. ID blijft 0.
// Neem over uit referentie/fosyxdbm/features/health/logic.go: NewSample; pas aan aan hosts.Container en procenten.
func NewSample(in SampleInput) Sample {
	cpu := math.Min(100, math.Max(0, in.Container.CPUPct))
	cpu = math.Round(cpu*10) / 10
	return Sample{
		TenantID:   in.TenantID,
		ClusterID:  in.ClusterID,
		NodeID:     in.NodeID,
		Bucket:     BucketOf(in.At),
		At:         in.At,
		Status:     in.State,
		MasterRole: in.Role,
		CPU:        cpu,
		MemUsed:    int64(in.Container.MemUsed),
		MemMax:     int64(in.Container.MemTotal),
		DiskUsed:   int64(in.Container.DiskUsed),
		DiskMax:    int64(in.Container.DiskTotal),
		Leaders:    in.Leaders,
		Tablets:    in.Tablets,
	}
}

// ToNodeHealth zet een node en zijn laatste meting om. Zonder meting (has=false): Status NodeUnknown, rest nul,
// SampledAt "". Met meting: Status/MasterRole/CPUPercent (= s.CPU)/Leaders/Tablets uit s; MemTotal = s.MemMax,
// MemFree = max(0, MemMax-MemUsed); idem schijf; SampledAt = s.At in UTC als RFC3339.
func ToNodeHealth(n dbclusters.Node, s Sample, has bool) NodeHealth {
	h := NodeHealth{NodeID: n.ID, Seq: n.Seq, IP: n.IP, ProxmoxNode: n.ProxmoxNode, ContainerID: n.ContainerID, Status: NodeUnknown}
	if !has {
		return h
	}
	free := func(max, used int64) int64 {
		if max > used {
			return max - used
		}
		return 0
	}
	h.Status = s.Status
	h.MasterRole = s.MasterRole
	h.CPUPercent = s.CPU
	h.MemUsed, h.MemFree, h.MemTotal = s.MemUsed, free(s.MemMax, s.MemUsed), s.MemMax
	h.DiskUsed, h.DiskFree, h.DiskTotal = s.DiskUsed, free(s.DiskMax, s.DiskUsed), s.DiskMax
	h.Leaders, h.Tablets = s.Leaders, s.Tablets
	h.SampledAt = s.At.UTC().Format(time.RFC3339)
	return h
}

// ToTrendPoints zet metingen om naar punten: laat metingen weg met At voor cutoff, en (als node niet leeg is) waarvan
// strconv.FormatInt(NodeID, 10) != node; sorteer op At, dan op NodeID; het resultaat is nooit nil.
// Neem over uit referentie/fosyxdbm/features/health/logic.go: ToTrendPoints; pas aan aan int64-id's.
func ToTrendPoints(samples []Sample, node string, cutoff time.Time) []TrendPoint {
	kept := make([]Sample, 0, len(samples))
	for _, s := range samples {
		if s.At.Before(cutoff) {
			continue
		}
		if node != "" && strconv.FormatInt(s.NodeID, 10) != node {
			continue
		}
		kept = append(kept, s)
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if !kept[i].At.Equal(kept[j].At) {
			return kept[i].At.Before(kept[j].At)
		}
		return kept[i].NodeID < kept[j].NodeID
	})
	pts := make([]TrendPoint, 0, len(kept))
	for _, s := range kept {
		pts = append(pts, TrendPoint{
			NodeID:     s.NodeID,
			At:         s.At.UTC().Format(time.RFC3339),
			Status:     s.Status,
			CPUPercent: s.CPU,
			MemUsed:    s.MemUsed,
			MemTotal:   s.MemMax,
			DiskUsed:   s.DiskUsed,
			DiskTotal:  s.DiskMax,
			Leaders:    s.Leaders,
		})
	}
	return pts
}

// TrendStart bepaalt de eerste te lezen bucket. first = BucketOf(now - Retention). after "" geeft first. Een after die
// niet met BucketLayout te parsen is geeft ("", ErrInvalidCursor). Anders next = NextBucket(after); is next < first dan first.
// Neem over uit referentie/fosyxdbm/features/health/logic.go: TrendStart.
func TrendStart(after string, now time.Time) (string, error) {
	first := BucketOf(now.Add(-Retention))
	if after == "" {
		return first, nil
	}
	if _, err := time.Parse(BucketLayout, after); err != nil {
		return "", ErrInvalidCursor
	}
	next := NextBucket(after)
	if next < first {
		return first, nil
	}
	return next, nil
}

// BuildStatusEvent maakt onderwerp en CloudEvent-JSON voor ch. Tenant = ch.Tenant als events.ValidToken, anders "default".
// Topic = events.BuildTopic{Tenant, TopicApp, TopicEntity, ActionNode of ActionCluster naar ch.Scope}. Event via
// events.NewEvent: Source EventSource, Type "com.fosyx.core.dbhealth."+actie, Subject = cluster-id als tekst (bij node:
// "<cluster>/<node-id>"), TenantID de gekozen tenant, Data = JSON van ChangeData (alle velden uit ch), tijd ch.At,
// id = het meegegeven id; daarna events.MarshalEvent. Fouten teruggeven.
// Neem over uit features/monitoring/logic.go: BuildChangeMessage; pas aan aan StatusChange en ChangeData.
func BuildStatusEvent(ch StatusChange, id string) (topic string, payload []byte, err error) {
	tenant := ch.Tenant
	if !events.ValidToken(tenant) {
		tenant = "default"
	}

	action := ActionCluster
	subject := strconv.FormatInt(ch.ClusterID, 10)
	if ch.Scope == ScopeNode {
		action = ActionNode
		subject = subject + "/" + strconv.FormatInt(ch.NodeID, 10)
	}

	topic, err = events.BuildTopic(events.Topic{
		Tenant: tenant,
		App:    TopicApp,
		Entity: TopicEntity,
		Action: action,
	})
	if err != nil {
		return "", nil, err
	}

	data, err := json.Marshal(ChangeData{
		Tenant:    tenant,
		ClusterID: ch.ClusterID,
		Cluster:   ch.ClusterName,
		NodeID:    ch.NodeID,
		Node:      ch.NodeSeq,
		Scope:     ch.Scope,
		OldStatus: ch.Old,
		NewStatus: ch.New,
		At:        ch.At,
	})
	if err != nil {
		return "", nil, err
	}

	e, err := events.NewEvent(events.NewEventInput{
		Source:   EventSource,
		Type:     "com.fosyx.core.dbhealth." + action,
		Subject:  subject,
		TenantID: tenant,
		Data:     data,
	}, ch.At, id)
	if err != nil {
		return "", nil, err
	}

	payload, err = events.MarshalEvent(e)
	if err != nil {
		return "", nil, err
	}
	return topic, payload, nil
}
