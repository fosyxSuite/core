package dbhealth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"sync"
	"time"

	"fosyx-platform/features/dbclusters"
)

// Collector meet clusters en bewaart metingen. Env.Store is de opslag van dbhealth, RT de koppelingen.
type Collector struct {
	Env Env
	RT  Runtime

	mu   sync.Mutex
	busy map[int64]bool
}

// begin markeert een cluster als in uitvoering; false als het al bezig is.
func (c *Collector) begin(id int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy == nil {
		c.busy = map[int64]bool{}
	}
	if c.busy[id] {
		return false
	}
	c.busy[id] = true
	return true
}

func (c *Collector) end(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.busy, id)
}

// Run meet meteen één keer en daarna bij elke tick; bij elke purge-tick draait PurgeOld.
func (c *Collector) Run(ctx context.Context, tick, purge <-chan time.Time) {
	_, _ = c.RunOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-tick:
			if !ok {
				return
			}
			_, _ = c.RunOnce(ctx)
		case <-purge:
			_, _ = PurgeOld(ctx, c.Env.Store, c.Env.Now())
		}
	}
}

// RunOnce meet alle meetbare clusters van alle tenants tegelijk (één goroutine per cluster, met recover en log.Printf
// zonder gegevens) en wacht tot ze klaar zijn; geeft het aantal gestarte clusters. Clusters ophalen met
// c.RT.Clusters.ListCluster(ctx, 200, offset) in pagina's tot een pagina korter is dan 200. Sla clusters over waarvan
// !Collectable(Status) of !c.begin(ID); roep c.end(ID) aan op het eind. Een fout bij één cluster stopt de anderen niet.
// Neem over uit referentie/fosyxdbm/features/health/service.go: RunOnce; pas aan aan int64-id's en alle tenants.
func (c *Collector) RunOnce(ctx context.Context) (int, error) {
	var all []dbclusters.Cluster
	for offset := 0; ; offset += 200 {
		page, err := c.RT.Clusters.ListCluster(ctx, 200, offset)
		if err != nil {
			return 0, err
		}
		all = append(all, page...)
		if len(page) < 200 {
			break
		}
	}
	var wg sync.WaitGroup
	started := 0
	for _, cl := range all {
		if !Collectable(cl.Status) || !c.begin(cl.ID) {
			continue
		}
		started++
		wg.Add(1)
		go func(cl dbclusters.Cluster) {
			defer wg.Done()
			defer c.end(cl.ID)
			defer func() {
				if r := recover(); r != nil {
					log.Printf("dbhealth: cluster %d: panic: %v", cl.ID, r)
				}
			}()
			if err := c.CollectCluster(ctx, cl); err != nil {
				log.Printf("dbhealth: cluster %d: %v", cl.ID, err)
			}
		}(cl)
	}
	wg.Wait()
	return started, nil
}

// CollectCluster meet één cluster. (1) nodes via c.RT.Clusters.ListNodesByCluster; geen nodes: return nil. (2) pctx met
// context.WithTimeout(ctx, c.RT.timeout()); probes, master := probeNodes(pctx, c.RT, nodes). (3) at := c.Env.Now()
// (één tijdstip voor alle nodes). Per node: host := HostOf(n.IP); st, has := master.Stats[host]; state :=
// NodeStateFor(probe, master.Reachable, has && st.Alive); sample := NewSample(SampleInput{TenantID: cl.TenantID, ... Role:
// master.Roles[host], Leaders: st.Leaders, Tablets: probe.Tablets}); c.Env.Store.CreateSample(ctx, &sample) (fout
// teruggeven); trackNode(ctx, c.Env, c.RT, cl, n, state) (fout onthouden, door met de rest). (4) states verzamelen; na alle
// nodes ApplyClusterStatus(ctx, c.Env, c.RT, cl, DeriveClusterStatus(cl.Status, states)). Geef de eerste fout.
// Een time-out of Proxmox-fout geeft per node status UNKNOWN (dus de clusterstatus blijft ongewijzigd).
// Neem over uit referentie/fosyxdbm/features/health/service.go: CollectCluster; pas aan aan Core.
func (c *Collector) CollectCluster(ctx context.Context, cl dbclusters.Cluster) error {
	nodes, err := c.RT.Clusters.ListNodesByCluster(ctx, cl.ID)
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return nil
	}
	pctx, cancel := context.WithTimeout(ctx, c.RT.timeout())
	defer cancel()
	probes, master := probeNodes(pctx, c.RT, nodes)
	at := c.Env.Now()
	var firstErr error
	states := make([]string, 0, len(nodes))
	for i, n := range nodes {
		probe := probes[i]
		host := HostOf(n.IP)
		st, has := master.Stats[host]
		state := NodeStateFor(probe, master.Reachable, has && st.Alive)
		sample := NewSample(SampleInput{
			TenantID:  cl.TenantID,
			ClusterID: cl.ID,
			NodeID:    n.ID,
			At:        at,
			State:     state,
			Role:      master.Roles[host],
			Container: probe.Container,
			Leaders:   st.Leaders,
			Tablets:   probe.Tablets,
		})
		if err := c.Env.Store.CreateSample(ctx, &sample); err != nil {
			return err
		}
		if err := trackNode(ctx, c.Env, c.RT, cl, n, state); err != nil && firstErr == nil {
			firstErr = err
		}
		states = append(states, state)
	}
	applyErr := ApplyClusterStatus(ctx, c.Env, c.RT, cl, DeriveClusterStatus(cl.Status, states))
	if firstErr == nil {
		firstErr = applyErr
	}
	return firstErr
}

// probeNodes meet alle nodes van één cluster. Containers: cs, err := rt.Hosts.Containers(ctx) (één aanroep); bij een fout
// krijgt elke node NodeProbe{PVEErr: true}. Anders per node de container via FindContainer(cs, n.ContainerID) (niet
// gevonden: lege container, dus DOWN) en, alleen als die "running" is, Tablets via rt.HTTP.Get(ctx,
// "http://"+HostOf(n.IP)+":9000/metrics") en ParseTabletCount (fout = 0). Daarnaast master := fetchMaster(ctx, rt, nodes).
// De probes staan in dezelfde volgorde als nodes. Gebruik de constanten TserverPort en MetricsPath.
func probeNodes(ctx context.Context, rt Runtime, nodes []dbclusters.Node) ([]NodeProbe, MasterView) {
	cs, err := rt.Hosts.Containers(ctx)
	probes := make([]NodeProbe, len(nodes))
	for i, n := range nodes {
		if err != nil {
			probes[i] = NodeProbe{PVEErr: true}
			continue
		}
		c, _ := FindContainer(cs, n.ContainerID)
		p := NodeProbe{Container: c}
		if c.Status == "running" {
			url := "http://" + HostOf(n.IP) + ":" + strconv.Itoa(TserverPort) + MetricsPath
			if body, err := rt.HTTP.Get(ctx, url); err == nil {
				if t, err := ParseTabletCount(body); err == nil {
					p.Tablets = t
				}
			}
		}
		probes[i] = p
	}
	master := fetchMaster(ctx, rt, nodes)
	return probes, master
}

// fetchMaster vraagt de masters van het cluster: per node (in volgorde) base := "http://"+HostOf(n.IP)+":7000" (MasterPort);
// rt.HTTP.Get(ctx, base+TserversPath) en ParseTserverStats; de eerste node waarvan beide slagen wint: Reachable = true, Stats;
// daarna rt.HTTP.Get(ctx, base+MastersPath) met ParseMasterRoles voor Roles (fout = lege Roles). Geen enkele node: Reachable
// false met lege (niet-nil) maps. Nodes zonder IP overslaan.
// Neem over uit referentie/fosyxdbm/features/health/service.go: fetchMaster.
func fetchMaster(ctx context.Context, rt Runtime, nodes []dbclusters.Node) MasterView {
	view := MasterView{Stats: map[string]TserverStat{}, Roles: map[string]string{}}
	for _, n := range nodes {
		host := HostOf(n.IP)
		if host == "" {
			continue
		}
		base := "http://" + host + ":" + strconv.Itoa(MasterPort)
		body, err := rt.HTTP.Get(ctx, base+TserversPath)
		if err != nil {
			continue
		}
		stats, err := ParseTserverStats(body)
		if err != nil {
			continue
		}
		view.Reachable, view.Stats = true, stats
		if mb, err := rt.HTTP.Get(ctx, base+MastersPath); err == nil {
			if roles, err := ParseMasterRoles(mb); err == nil {
				view.Roles = roles
			}
		}
		return view
	}
	return view
}

// trackNode vergelijkt state met de laatst bekende status van de node (c.Store.GetNodeMarkByNode(ctx, n.ID)).
// ErrNotFound (eerste meting): maak NodeMark{TenantID, ClusterID, NodeID, Status: state, UpdatedAt: env.Now()}, geen event.
// Zelfde status: niets. Andere status: publish(ctx, rt, StatusChange{Tenant: fmt.Sprint(cl.TenantID), ClusterID, ClusterName,
// NodeID, NodeSeq, Scope: ScopeNode, Old, New, At: env.Now()}); ALLEEN als dat lukt het merk bijwerken (UpdateNodeMark). Mislukt
// publiceren: fout teruggeven, merk blijft (volgende meting probeert opnieuw). Precies één event per wijziging.
func trackNode(ctx context.Context, env Env, rt Runtime, cl dbclusters.Cluster, n dbclusters.Node, state string) error {
	now := env.Now()

	mark, err := env.Store.GetNodeMarkByNode(ctx, n.ID)
	if errors.Is(err, ErrNotFound) {
		return env.Store.CreateNodeMark(ctx, &NodeMark{
			TenantID:  cl.TenantID,
			ClusterID: cl.ID,
			NodeID:    n.ID,
			Status:    state,
			UpdatedAt: now,
		})
	}
	if err != nil {
		return err
	}

	if mark.Status == state {
		return nil
	}

	if err := publish(ctx, rt, StatusChange{
		Tenant:      fmt.Sprint(cl.TenantID),
		ClusterID:   cl.ID,
		ClusterName: cl.Name,
		NodeID:      n.ID,
		NodeSeq:     n.Seq,
		Scope:       ScopeNode,
		Old:         mark.Status,
		New:         state,
		At:          now,
	}); err != nil {
		return err
	}

	mark.Status = state
	mark.UpdatedAt = now
	return env.Store.UpdateNodeMark(ctx, &mark)
}

// ApplyClusterStatus zet de clusterstatus op `to` als to != cl.Status en dbclusters.CanTransition(cl.Status, to). Lees het
// cluster opnieuw (rt.Clusters.GetCluster) en doe niets als de status inmiddels anders is dan cl.Status. Publiceer eerst
// het event (publish met Scope ScopeCluster, Old = cl.Status, New = to, NodeID 0); alleen bij succes: Status = to,
// UpdatedAt = env.Now(), rt.Clusters.UpdateCluster. Bij ongewijzigde of niet-toegestane status: geen event, geen update.
// Neem over uit referentie/fosyxdbm/features/health/service.go: ApplyStatus; pas aan aan Core en events.
func ApplyClusterStatus(ctx context.Context, env Env, rt Runtime, cl dbclusters.Cluster, to string) error {
	if to == cl.Status || !dbclusters.CanTransition(cl.Status, to) {
		return nil
	}

	cur, err := rt.Clusters.GetCluster(ctx, cl.ID)
	if err != nil {
		return err
	}
	if cur.Status != cl.Status {
		return nil
	}

	now := env.Now()
	if err := publish(ctx, rt, StatusChange{
		Tenant:      fmt.Sprint(cl.TenantID),
		ClusterID:   cl.ID,
		ClusterName: cl.Name,
		NodeID:      0,
		Scope:       ScopeCluster,
		Old:         cl.Status,
		New:         to,
		At:          now,
	}); err != nil {
		return err
	}

	cur.Status = to
	cur.UpdatedAt = now
	return rt.Clusters.UpdateCluster(ctx, &cur)
}

// publish maakt een event-id (newEventID), bouwt onderwerp en payload met BuildStatusEvent en publiceert met
// rt.Emit.Emit(ctx, ch.Tenant, topic, payload). Fouten teruggeven.
func publish(ctx context.Context, rt Runtime, ch StatusChange) error {
	id, err := newEventID()
	if err != nil {
		return err
	}
	topic, payload, err := BuildStatusEvent(ch, id)
	if err != nil {
		return err
	}
	return rt.Emit.Emit(ctx, ch.Tenant, topic, payload)
}

// PurgeOld verwijdert metingen strikt ouder dan Retention in batches van PurgeBatch: herhaal zolang ctx leeft:
// batch := st.ListSample(ctx, PurgeBatch, 0) (staat op id, dus oudste eerst); verwijder met st.DeleteSample de rijen waarvoor
// IsExpired(s.At, now); stop als er in deze batch niets verwijderd is of de batch korter is dan PurgeBatch. Geeft het aantal
// verwijderd. Metingen jonger dan 24 uur blijven staan.
// Neem over uit referentie/fosyxdbm/features/health/service.go: PurgeOld; pas aan aan int64-id's.
func PurgeOld(ctx context.Context, st Store, now time.Time) (int, error) {
	total := 0
	for ctx.Err() == nil {
		batch, err := st.ListSample(ctx, PurgeBatch, 0)
		if err != nil {
			return total, err
		}
		removed := 0
		for _, s := range batch {
			if !IsExpired(s.At, now) {
				continue
			}
			if err := st.DeleteSample(ctx, s.ID); err != nil {
				return total, err
			}
			removed++
		}
		total += removed
		if removed == 0 || len(batch) < PurgeBatch {
			break
		}
	}
	return total, nil
}

// LatestSamples geeft per node de nieuwste meting. Loop de uurbuckets van BucketOf(now) terug (hoogstens MaxTrendBuckets):
// st.ListSamplesByBucket(ctx, clusterID, bucket); voeg toe met LatestPerNode, waarbij een node uit een nieuwere bucket
// voorrang houdt. Stop zodra er `want` nodes gevonden zijn (want <= 0: geef direct een lege map). Nooit nil.
func LatestSamples(ctx context.Context, st Store, clusterID int64, now time.Time, want int) (map[int64]Sample, error) {
	out := map[int64]Sample{}
	if want <= 0 {
		return out, nil
	}
	for i := 0; i < MaxTrendBuckets && len(out) < want; i++ {
		bucket := BucketOf(now.UTC().Add(-time.Duration(i) * time.Hour))
		samples, err := st.ListSamplesByBucket(ctx, clusterID, bucket)
		if err != nil {
			return out, err
		}
		for nodeID, s := range LatestPerNode(samples) {
			if _, ok := out[nodeID]; !ok {
				out[nodeID] = s
			}
		}
	}
	return out, nil
}

// TenantStatuses geeft de actuele status van alle clusters van tenantID voor Core-monitoring: clusters via
// rt.Clusters.ListClustersByTenant, per cluster de nodes (ListNodesByCluster) en LatestSamples(ctx, env.Store, cl.ID,
// env.Now(), len(nodes)). ClusterStatus{ID, Name, Status: cl.Status, Nodes} met per node NodeBrief{NodeID, Seq, Status: de
// status van de laatste meting of NodeUnknown}. Op Seq; Nodes en het resultaat zijn nooit nil. Fouten teruggeven.
func TenantStatuses(ctx context.Context, env Env, rt Runtime, tenantID int64) ([]ClusterStatus, error) {
	clusters, err := rt.Clusters.ListClustersByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]ClusterStatus, 0, len(clusters))
	for _, cl := range clusters {
		nodes, err := rt.Clusters.ListNodesByCluster(ctx, cl.ID)
		if err != nil {
			return nil, err
		}
		latest, err := LatestSamples(ctx, env.Store, cl.ID, env.Now(), len(nodes))
		if err != nil {
			return nil, err
		}
		briefs := make([]NodeBrief, 0, len(nodes))
		for _, n := range nodes {
			status := NodeUnknown
			if s, ok := latest[n.ID]; ok {
				status = s.Status
			}
			briefs = append(briefs, NodeBrief{NodeID: n.ID, Seq: n.Seq, Status: status})
		}
		sort.Slice(briefs, func(i, j int) bool { return briefs[i].Seq < briefs[j].Seq })
		out = append(out, ClusterStatus{ID: cl.ID, Name: cl.Name, Status: cl.Status, Nodes: briefs})
	}
	return out, nil
}
