package dbinstall

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/hosts"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Alle stappen: func(ctx, p Params, log). Ze moeten idempotent zijn (Resumable): een herhaling slaat af wat al klaar is.
// Uitvoeren van commando's in containers: p.Exec.Do(ctx, p.Conn, dbpct.Command{Sub: dbpct.SubExec|dbpct.SubPush, VMID, Program,
// Args, Src, Dst, Perms}); een exitcode != 0 of een fout is een fout (maak een kleine hulpfunctie runPct zoals in de referentie).
// Containers en Proxmox-taken: p.Containers met p.Conn. Templates: p.HostsRT.Adapter (hosts.Adapter) met p.Conn.
// Cluster en nodes: p.Clusters (dbclusters.Store); de Debian-container gebruikt de gegevens van p.Job (Storage, Bridge, Gateway,
// IPs = strings.Split(p.Job.IPs, ","), BaseVMID). Plaats hulpfuncties en tests in nieuwe bestanden (steps_*.go, steps_*_test.go).
// Neem de bijbehorende tests uit de referentie over (aangepast aan deze types) in steps_test.go.

// createContainers is stap 1: Containers aanmaken.
// Neem over uit referentie/fosyxdbm/features/install/steps.go: createContainers, ensureContainer, resolveIP, needsContainer en
// uit template_steps.go/template_logic.go: resolveTemplate (maar met ChooseTemplate uit logic.go en hosts.Adapter). Verschillen:
// (a) plan = NodePlan(cluster.Name, len(nodes), p.Job.BaseVMID, ips); node-ContainerID != 0 = hergebruiken (niet opnieuw maken).
// (b) Template alleen zoeken als minstens één node nog geen container heeft: storages := Adapter.TemplateStorages(ctx, conn); per
// storage Adapter.StorageTemplates → locals; als locals leeg: apps := hosts.CleanAppliances(Adapter.Appliances(...)); choice :=
// ChooseTemplate("", locals, apps, storages). Is choice.Download: log "Template downloaden..." en upid := Adapter.DownloadTemplate(ctx,
// conn, choice.Storage, choice.File); p.Containers.Wait(ctx, conn, upid, p.timeout()). Is er een lokale: NIETS downloaden.
// (c) Maken: p.Containers.Create(ctx, conn, ContainerSpec{...}) -> vmid; sla node.ContainerID direct op (UpdateNode); start met
// p.Containers.Do(ctx, conn, vmid, "start"); IP: statisch = StripCIDR, "dhcp" = `cat /proc/net/fib_trie` via p.Exec + ParseLocalIP
// (max 10 pogingen, p.sleep(2s)); sla node.IP op. (d) Log per container; sluit af met log("info", "<n> containers ready").
func createContainers(ctx context.Context, p Params, log func(level, msg string)) error {
	cl, err := p.Clusters.GetCluster(ctx, p.ClusterID)
	if err != nil {
		return err
	}
	nodes, err := p.Clusters.ListNodesByCluster(ctx, p.ClusterID)
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return errors.New("cluster has no nodes")
	}
	var ips []string
	if strings.TrimSpace(p.Job.IPs) != "" {
		ips = strings.Split(p.Job.IPs, ",")
	}
	plan, err := NodePlan(cl.Name, len(nodes), p.Job.BaseVMID, ips)
	if err != nil {
		return err
	}
	if needsContainer(nodes) {
		tpl, err := resolveTemplate(ctx, p, log)
		if err != nil {
			return err
		}
		p.Template = tpl
	}
	for i := range nodes {
		if err := ensureContainer(ctx, p, nodes[i], plan[i], log); err != nil {
			return fmt.Errorf("node %s: %w", plan[i].Hostname, err)
		}
	}
	log("info", fmt.Sprintf("%d containers ready", len(nodes)))
	return nil
}

// needsContainer is waar als minstens één node nog geen container heeft.
func needsContainer(nodes []dbclusters.Node) bool {
	for _, n := range nodes {
		if n.ContainerID == 0 {
			return true
		}
	}
	return false
}

// resolveTemplate kiest het volume-ID van de template; downloadt alleen als er geen lokale Debian 12-template is.
func resolveTemplate(ctx context.Context, p Params, log func(level, msg string)) (string, error) {
	conn := p.Conn
	ad := p.HostsRT.Adapter
	storages, err := ad.TemplateStorages(ctx, conn)
	if err != nil {
		return "", fmt.Errorf("opslag ophalen: %w", err)
	}
	var locals []string
	for _, st := range storages {
		vols, err := ad.StorageTemplates(ctx, conn, st)
		if err != nil {
			return "", fmt.Errorf("templates in %s ophalen: %w", st, err)
		}
		locals = append(locals, vols...)
	}
	var apps []hosts.Appliance
	if len(locals) == 0 {
		raw, err := ad.Appliances(ctx, conn)
		if err != nil {
			return "", fmt.Errorf("catalogus ophalen: %w", err)
		}
		apps = hosts.CleanAppliances(raw)
	}
	choice, err := ChooseTemplate("", locals, apps, storages)
	if err != nil {
		return "", err
	}
	if !choice.Download {
		log("info", "Template gekozen: "+choice.VolID)
		return choice.VolID, nil
	}
	log("info", "Template downloaden...")
	upid, err := ad.DownloadTemplate(ctx, conn, choice.Storage, choice.File)
	if err != nil {
		return "", fmt.Errorf("template downloaden: %w", err)
	}
	if err := p.Containers.Wait(ctx, conn, upid, p.timeout()); err != nil {
		return "", fmt.Errorf("wachten op template-download: %w", err)
	}
	log("info", "Template gedownload: "+choice.VolID)
	return choice.VolID, nil
}

// ensureContainer maakt (of hergebruikt) de container van één node, start hem en slaat het IP op.
func ensureContainer(ctx context.Context, p Params, n dbclusters.Node, item NodePlanItem, log func(level, msg string)) error {
	conn := p.Conn
	vmid := n.ContainerID
	if vmid != 0 {
		log("info", fmt.Sprintf("reusing container %d", vmid))
	} else {
		id, err := p.Containers.Create(ctx, conn, ContainerSpec{
			VMID:     item.VMID,
			Hostname: item.Hostname,
			Template: p.Template,
			Storage:  p.Job.Storage,
			Bridge:   p.Job.Bridge,
			IP:       item.IP,
			Gateway:  p.Job.Gateway,
			VCPU:     n.VCPU,
			MemoryMB: n.MemoryMB,
			DiskGB:   n.DiskGB,
		})
		if err != nil {
			return err
		}
		vmid = id
		n.ContainerID = vmid
		if err := p.Clusters.UpdateNode(ctx, &n); err != nil {
			return err
		}
		log("info", fmt.Sprintf("created container %d (%s)", vmid, item.Hostname))
	}
	if err := p.Containers.Do(ctx, conn, vmid, "start"); err != nil {
		return err
	}
	ip, err := resolveIP(ctx, p, vmid, item.IP)
	if err != nil {
		return err
	}
	n.IP = ip
	if err := p.Clusters.UpdateNode(ctx, &n); err != nil {
		return err
	}
	log("info", fmt.Sprintf("container %d started, ip %s", vmid, ip))
	return nil
}

// resolveIP geeft het IP van een gestarte container: statisch via stripCIDR, bij "dhcp" via /proc/net/fib_trie (max 10 pogingen).
func resolveIP(ctx context.Context, p Params, vmid int, ip string) (string, error) {
	if ip != "dhcp" {
		return stripCIDR(ip), nil
	}
	for i := 0; i < 10; i++ {
		res, err := p.Exec.Do(ctx, p.Conn, dbpct.Command{
			Sub:     dbpct.SubExec,
			VMID:    vmid,
			Program: "cat",
			Args:    []string{"/proc/net/fib_trie"},
		})
		if err != nil {
			return "", err
		}
		if res.ExitCode != 0 {
			return "", fmt.Errorf("cat /proc/net/fib_trie in %d: exit %d: %s", vmid, res.ExitCode, res.Output)
		}
		if got := parseLocalIP(res.Output); got != "" {
			return got, nil
		}
		p.sleep(2 * time.Second)
	}
	return "", errors.New("geen IP-adres gevonden voor de container")
}

// parseLocalIP zoekt in /proc/net/fib_trie het eerste lokale IPv4-adres dat niet met 127. begint. Geen gevonden → "".
func parseLocalIP(fibTrie string) string {
	lines := strings.Split(fibTrie, "\n")
	for i, line := range lines {
		t := strings.TrimSpace(line)
		idx := strings.Index(t, "|--")
		if idx < 0 {
			continue
		}
		ip := strings.TrimSpace(t[idx+3:])
		if ip == "" || strings.HasPrefix(ip, "127.") || strings.Count(ip, ".") != 3 {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if strings.Contains(lines[j], "/") {
				if strings.Contains(lines[j], "/32 host LOCAL") {
					return ip
				}
				break
			}
		}
	}
	return ""
}

// configureSystems is stap 2: Systeeminstellingen.
// Neem over uit referentie/fosyxdbm/features/install/steps.go: configureSystems en configureNode, plus LimitsConf en SysctlConf uit
// logic.go (zet die als pure functies in logic_system.go). Schrijf de bestanden in p.WorkDir en push ze met dbpct.SubPush;
// apt-get install -y chrony, systemctl enable --now chrony, chronyc makestep, sysctl --system (mislukt = log "warn", geen fout).
func configureSystems(ctx context.Context, p Params, log func(level, msg string)) error {
	nodes, err := p.Clusters.ListNodesByCluster(ctx, p.ClusterID)
	if err != nil {
		return fmt.Errorf("list nodes: %w", err)
	}
	if len(nodes) == 0 {
		return errors.New("cluster has no nodes")
	}
	for _, n := range nodes {
		if n.ContainerID == 0 {
			return fmt.Errorf("node %d has no container", n.Seq)
		}
	}
	for _, n := range nodes {
		if err := configureNode(ctx, p, n.ContainerID, log); err != nil {
			return fmt.Errorf("container %d: %w", n.ContainerID, err)
		}
	}
	log("info", fmt.Sprintf("%d containers configured", len(nodes)))
	return nil
}

// configureNode zet ulimits, sysctl en tijdsynchronisatie in één container.
func configureNode(ctx context.Context, p Params, vmid int, log func(level, msg string)) error {
	files := []struct{ name, content, dst string }{
		{"limits.conf", limitsConf(), "/etc/security/limits.d/99-yugabyte.conf"},
		{"sysctl.conf", sysctlConf(), "/etc/sysctl.d/99-yugabyte.conf"},
	}
	for _, f := range files {
		src, err := writeHostFile(p.WorkDir, f.name, f.content)
		if err != nil {
			return err
		}
		if _, err := runPct(ctx, p, dbpct.Command{
			Sub:   dbpct.SubPush,
			VMID:  vmid,
			Src:   src,
			Dst:   f.dst,
			Perms: "644",
		}); err != nil {
			return err
		}
	}
	execs := []struct {
		prog string
		args []string
	}{
		{"apt-get", []string{"install", "-y", "chrony"}},
		{"systemctl", []string{"enable", "--now", "chrony"}},
		{"chronyc", []string{"makestep"}},
	}
	for _, e := range execs {
		if _, err := runPct(ctx, p, dbpct.Command{
			Sub:     dbpct.SubExec,
			VMID:    vmid,
			Program: e.prog,
			Args:    e.args,
		}); err != nil {
			return err
		}
	}
	if _, err := runPct(ctx, p, dbpct.Command{
		Sub:     dbpct.SubExec,
		VMID:    vmid,
		Program: "sysctl",
		Args:    []string{"--system"},
	}); err != nil {
		log("warn", fmt.Sprintf("container %d: sysctl --system failed: %v", vmid, err))
	}
	log("info", fmt.Sprintf("container %d: ulimits, sysctl and chrony set", vmid))
	return nil
}

// runPct voert c uit via p.Exec; een fout of een exitcode ≠ 0 is een fout (met uitvoer).
func runPct(ctx context.Context, p Params, c dbpct.Command) (dbpct.Result, error) {
	c.Secrets = p.Secrets()
	res, err := p.Exec.Do(ctx, p.Conn, c)
	if err != nil {
		return res, err
	}
	if res.ExitCode != 0 {
		return res, fmt.Errorf("pct %s %d: exit %d: %s", c.Sub, c.VMID, res.ExitCode, res.Output)
	}
	return res, nil
}

// writeHostFile schrijft content naar dir/name (map aanmaken, modus 0644) en geeft het pad.
func writeHostFile(dir, name, content string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, []byte(content), 0o644)
}

// limitsConf is de inhoud van het limits.d-bestand: soft en hard nofile en nproc voor "*" en "root", elke regel eindigt met newline.
func limitsConf() string {
	const noFile = 1048576
	var b strings.Builder
	for _, who := range []string{"*", "root"} {
		for _, item := range []string{"nofile", "nproc"} {
			for _, kind := range []string{"soft", "hard"} {
				fmt.Fprintf(&b, "%s %s %s %d\n", who, kind, item, noFile)
			}
		}
	}
	return b.String()
}

// sysctlConf is de inhoud van het sysctl.d-bestand: vm.swappiness = 0, vm.max_map_count = 262144, net.core.somaxconn = 1024.
func sysctlConf() string {
	return "vm.swappiness = 0\n" +
		"vm.max_map_count = 262144\n" +
		"net.core.somaxconn = 1024\n"
}

// installYugabyte is stap 3: YugabyteDB installeren.
// Versie = cluster.Version, ondersteund = p.Versions; tarball ophalen via p.Fetcher, checksum controleren, daarna per container
// pushen en uitpakken.
func installYugabyte(ctx context.Context, p Params, log func(level, msg string)) error {
	cl, err := p.Clusters.GetCluster(ctx, p.ClusterID)
	if err != nil {
		return err
	}
	if err := checkVersion(cl.Version, p.Versions); err != nil {
		return err
	}
	if _, err := tarballFileName(cl.Version); err != nil {
		return err
	}
	nodes, err := readyNodes(ctx, p)
	if err != nil {
		return err
	}
	path, expected, err := p.Fetcher.Fetch(ctx, cl.Version, p.WorkDir)
	if err != nil {
		return fmt.Errorf("fetch tarball: %w", err)
	}
	log("info", "tarball downloaded: "+filepath.Base(path))
	sum, err := fileSHA256(path)
	if err != nil {
		return err
	}
	if err := verifyChecksum(sum, expected); err != nil {
		return err
	}
	log("info", "checksum verified (sha256 "+sum+")")
	for _, n := range nodes {
		if err := installNode(ctx, p, n.ContainerID, path, log); err != nil {
			return fmt.Errorf("container %d: %w", n.ContainerID, err)
		}
	}
	log("info", fmt.Sprintf("YugabyteDB %s installed in %d containers", cl.Version, len(nodes)))
	return nil
}

// checkVersion geeft nil als version exact in supported staat (hoofdlettergevoelig, geen trim).
func checkVersion(version string, supported []string) error {
	for _, v := range supported {
		if v == version {
			return nil
		}
	}
	list := "geen"
	if len(supported) > 0 {
		list = strings.Join(supported, ", ")
	}
	return fmt.Errorf("%w: versie %q (ondersteund: %s)", ErrValidation, version, list)
}

// verifyChecksum vergelijkt actual (hex) met het eerste woord van expected (ook "hash  bestandsnaam"), hoofdletterongevoelig.
func verifyChecksum(actual, expected string) error {
	fields := strings.Fields(expected)
	if len(fields) == 0 || !strings.EqualFold(actual, fields[0]) {
		return errors.New("tarball checksum mismatch")
	}
	return nil
}

// fileSHA256 geeft de hex-SHA-256 van een bestand.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// readyNodes geeft de nodes van p.ClusterID gesorteerd op Seq; een node zonder container of IP is een fout.
func readyNodes(ctx context.Context, p Params) ([]dbclusters.Node, error) {
	list, err := p.Clusters.ListNodesByCluster(ctx, p.ClusterID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("cluster has no nodes")
	}
	nodes := make([]dbclusters.Node, len(list))
	copy(nodes, list)
	sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].Seq < nodes[j].Seq })
	for _, n := range nodes {
		if n.ContainerID == 0 || n.IP == "" {
			return nil, fmt.Errorf("node %d not ready (container or ip missing)", n.Seq)
		}
	}
	return nodes, nil
}

// installNode zet het tarball in één container, alleen via runPct met argumenten als losse elementen.
func installNode(ctx context.Context, p Params, vmid int, tarball string, log func(level, msg string)) error {
	const (
		ybRoot       = "/opt/yugabyte"
		ybTarballDst = "/opt/yugabyte.tar.gz"
		ybBaseDir    = "/var/lib/yugabyte"
		ybBinLink    = "/usr/local/bin/yugabyted"
		ybBinTarget  = "/opt/yugabyte/bin/yugabyted"
		ybPostLink   = "/usr/local/bin/post_install.sh"
		ybPostTarget = "/opt/yugabyte/bin/post_install.sh"
	)
	cmds := []dbpct.Command{
		{Sub: dbpct.SubExec, VMID: vmid, Program: "apt-get", Args: []string{"install", "-y", "python3", "libatomic1"}},
		{Sub: dbpct.SubExec, VMID: vmid, Program: "mkdir", Args: []string{"-p", ybRoot, ybBaseDir}},
		{Sub: dbpct.SubPush, VMID: vmid, Src: tarball, Dst: ybTarballDst, Perms: "644"},
		{Sub: dbpct.SubExec, VMID: vmid, Program: "tar", Args: []string{"-xzf", ybTarballDst, "-C", ybRoot, "--strip-components=1"}},
		{Sub: dbpct.SubExec, VMID: vmid, Program: "ln", Args: []string{"-sf", ybBinTarget, ybBinLink}},
		{Sub: dbpct.SubExec, VMID: vmid, Program: "ln", Args: []string{"-sf", ybPostTarget, ybPostLink}},
		{Sub: dbpct.SubExec, VMID: vmid, Program: "post_install.sh"},
	}
	for _, c := range cmds {
		if _, err := runPct(ctx, p, c); err != nil {
			return err
		}
	}
	log("info", fmt.Sprintf("container %d: YugabyteDB files installed", vmid))
	return nil
}

// startFirstNode is stap 4: Eerste node starten.
// Neem over uit referentie/fosyxdbm/features/install/yb_steps.go: startFirstNode en startNode, met StartArgs (logic.go) en
// ReplicationFactor. Is de node al gestart (herhaling), dan geen fout.
func startFirstNode(ctx context.Context, p Params, log func(level, msg string)) error {
	nodes, err := readyNodes(ctx, p)
	if err != nil {
		return err
	}
	rf, err := ReplicationFactor(len(nodes))
	if err != nil {
		return err
	}
	running, err := startNode(ctx, p, nodes[0].ContainerID, nodes[0].IP, "", rf)
	if err != nil {
		return fmt.Errorf("first node: %w", err)
	}
	if running {
		log("info", fmt.Sprintf("first node %s already running (RF %d)", nodes[0].IP, rf))
		return nil
	}
	log("info", fmt.Sprintf("first node %s started standalone (RF %d)", nodes[0].IP, rf))
	return nil
}

// startNode start yugabyted in één container, standalone als join leeg is. Geeft true terug als de node al draaide.
func startNode(ctx context.Context, p Params, vmid int, ip, join string, rf int) (bool, error) {
	args, err := StartArgs(ip, join, rf)
	if err != nil {
		return false, err
	}
	c := dbpct.Command{Sub: dbpct.SubExec, VMID: vmid, Program: "yugabyted", Args: args, Secrets: p.Secrets()}
	res, err := p.Exec.Do(ctx, p.Conn, c)
	if err != nil {
		return false, err
	}
	if res.ExitCode == 0 {
		return false, nil
	}
	if strings.Contains(strings.ToLower(res.Output), "already running") {
		return true, nil
	}
	return false, fmt.Errorf("pct %s %d: exit %d: %s", c.Sub, c.VMID, res.ExitCode, res.Output)
}

// joinNodes is stap 5: Overige nodes joinen.
// Neem over uit referentie/fosyxdbm/features/install/yb_steps.go: joinNodes (join = IP van node 1). Bij één node: log "no other
// nodes" en klaar.
func joinNodes(ctx context.Context, p Params, log func(level, msg string)) error {
	nodes, err := readyNodes(ctx, p)
	if err != nil {
		return err
	}
	rf, err := ReplicationFactor(len(nodes))
	if err != nil {
		return err
	}
	if len(nodes) == 1 {
		log("info", "no other nodes to join (single node, RF 1)")
		return nil
	}
	for _, n := range nodes[1:] {
		if _, err := startNode(ctx, p, n.ContainerID, n.IP, nodes[0].IP, rf); err != nil {
			return fmt.Errorf("node %d: %w", n.Seq, err)
		}
	}
	log("info", fmt.Sprintf("%d nodes joined %s (RF %d)", len(nodes)-1, nodes[0].IP, rf))
	return nil
}

// checkHealth is stap 6: Gezondheid controleren.
// Wacht tot alle nodes als master én als ALIVE tablet server meedoen. Anders een fout die de
// ontbrekende nodes noemt (geen geheimen).
func checkHealth(ctx context.Context, p Params, log func(level, msg string)) error {
	nodes, err := readyNodes(ctx, p)
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return errors.New("geen nodes voor gezondheidscontrole")
	}
	want := make([]string, len(nodes))
	for i, n := range nodes {
		want[i] = stripCIDR(n.IP)
	}
	host := want[0]
	wait, interval := p.Wait, p.Interval
	if wait == 0 {
		wait = 3 * time.Minute
	}
	if interval == 0 {
		interval = 5 * time.Second
	}
	attempts := healthAttempts(wait, interval)
	missM := append([]string{}, want...)
	missT := append([]string{}, want...)
	var last error
	for i := 1; i <= attempts; i++ {
		m, t, err := pollOnce(ctx, p, host)
		if err != nil {
			last = err
		} else {
			last = nil
			missM = missingNodes(want, m)
			missT = missingNodes(want, t)
			if len(missM) == 0 && len(missT) == 0 {
				log("info", fmt.Sprintf("cluster healthy: %d masters and %d tablet servers alive", len(want), len(want)))
				return nil
			}
		}
		if i < attempts {
			log("info", fmt.Sprintf("attempt %d/%d: waiting for masters %v, tablet servers %v", i, attempts, missM, missT))
			p.sleep(interval)
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}
	msg := fmt.Sprintf("cluster health check timed out after %d attempts: masters missing [%s]; tablet servers missing [%s]",
		attempts, joinOrNone(missM), joinOrNone(missT))
	if last != nil {
		msg += "; last error: " + last.Error()
	}
	return errors.New(msg)
}

// pollOnce haalt bij host (zonder CIDR, geen poort) de masters en tablet servers op via p.HTTP.Get.
// Elke fout (HTTP of parse) ongewijzigd teruggeven.
func pollOnce(ctx context.Context, p Params, host string) (masters, tservers []string, err error) {
	base := net.JoinHostPort(host, strconv.Itoa(7000))
	body, err := p.HTTP.Get(ctx, "http://"+base+"/api/v1/masters")
	if err != nil {
		return nil, nil, err
	}
	masters, err = parseMasterHosts(body)
	if err != nil {
		return nil, nil, err
	}
	body, err = p.HTTP.Get(ctx, "http://"+base+"/api/v1/tablet-servers")
	if err != nil {
		return nil, nil, err
	}
	tservers, err = parseTserverHosts(body)
	if err != nil {
		return nil, nil, err
	}
	return masters, tservers, nil
}

// parseMasterHosts geeft de unieke, oplopend gesorteerde private RPC-hosts van alle masters (nooit nil).
func parseMasterHosts(body []byte) ([]string, error) {
	var resp struct {
		Masters []struct {
			Registration struct {
				PrivateRPCAddresses []struct {
					Host string `json:"host"`
				} `json:"private_rpc_addresses"`
			} `json:"registration"`
		} `json:"masters"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse masters: %w", err)
	}
	set := make(map[string]struct{})
	for _, m := range resp.Masters {
		for _, a := range m.Registration.PrivateRPCAddresses {
			if a.Host != "" {
				set[a.Host] = struct{}{}
			}
		}
	}
	hosts := make([]string, 0, len(set))
	for h := range set {
		hosts = append(hosts, h)
	}
	sort.Strings(hosts)
	return hosts, nil
}

// parseTserverHosts geeft de unieke, oplopend gesorteerde hosts van de tablet servers met status "ALIVE" (nooit nil).
func parseTserverHosts(body []byte) ([]string, error) {
	var data map[string]map[string]map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("parse tablet servers: %w", err)
	}
	set := make(map[string]struct{})
	for _, placement := range data {
		for hostPort, info := range placement {
			status, ok := info["status"].(string)
			if !ok || status != "ALIVE" {
				continue
			}
			host, _, err := net.SplitHostPort(hostPort)
			if err != nil {
				host = hostPort
			}
			set[host] = struct{}{}
		}
	}
	hosts := make([]string, 0, len(set))
	for h := range set {
		hosts = append(hosts, h)
	}
	sort.Strings(hosts)
	return hosts, nil
}

// missingNodes geeft de adressen uit want die niet in have voorkomen, gesorteerd oplopend en nooit nil.
func missingNodes(want, have []string) []string {
	haveSet := make(map[string]struct{}, len(have))
	for _, h := range have {
		haveSet[stripCIDR(h)] = struct{}{}
	}
	missingSet := make(map[string]struct{})
	for _, w := range want {
		w = stripCIDR(w)
		if _, ok := haveSet[w]; !ok {
			missingSet[w] = struct{}{}
		}
	}
	missing := make([]string, 0, len(missingSet))
	for m := range missingSet {
		missing = append(missing, m)
	}
	sort.Strings(missing)
	return missing
}

// healthAttempts geeft wait / interval (naar beneden), minimaal 1; wait <= 0 of interval <= 0 → 1.
func healthAttempts(wait, interval time.Duration) int {
	if wait <= 0 || interval <= 0 {
		return 1
	}
	n := int(wait / interval)
	if n < 1 {
		return 1
	}
	return n
}

// joinOrNone voegt de elementen samen met ", " of geeft "none" bij een lege lijst.
func joinOrNone(l []string) string {
	if len(l) == 0 {
		return "none"
	}
	return strings.Join(l, ", ")
}

// createDatabase is stap 7: Database en gebruiker aanmaken; daarna cluster RUNNING.
// Neem over uit referentie/fosyxdbm/features/install/db_steps.go: createDatabase, ensurePassword, markRunning, objectsExist en uit
// db_logic.go: ValidateIdent, QuoteIdent, GenerateDBPassword, DBStatements (pure, in logic_db.go). Wachtwoord versleuteld met
// p.Sealer in cluster.PasswordCipher; nooit in een log of foutmelding (maskeer met strings.ReplaceAll). Na afloop: cluster status
// dbclusters.StatusRunning (via dbclusters.CheckTransition) en UpdatedAt = tijd van p.Job/p.Runtime (gebruik time.Now als er geen klok is).
func createDatabase(ctx context.Context, p Params, log func(level, msg string)) error {
	const (
		ysqlPort         = 5433
		passwordLen      = 24
		passwordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
		roleExistsSQL    = "SELECT 1 FROM pg_roles WHERE rolname = $1 LIMIT 1"
		dbExistsSQL      = "SELECT 1 FROM pg_database WHERE datname = $1 LIMIT 1"
	)

	// validateIdent controleert een database- of gebruikersnaam: ^[a-z][a-z0-9_]{0,62}$, niet gereserveerd.
	validateIdent := func(kind, name string) error {
		bad := fmt.Errorf("%w: %s %q", ErrValidation, kind, name)
		if len(name) == 0 || len(name) > 63 {
			return bad
		}
		for i := 0; i < len(name); i++ {
			c := name[i]
			isLetter := c >= 'a' && c <= 'z'
			isOther := (c >= '0' && c <= '9') || c == '_'
			if (i == 0 && !isLetter) || (!isLetter && !isOther) {
				return bad
			}
		}
		switch name {
		case "postgres", "yugabyte", "template0", "template1", "public":
			return bad
		}
		if strings.HasPrefix(name, "pg_") || strings.HasPrefix(name, "yb_") {
			return bad
		}
		return nil
	}

	// maskSecret vervangt elk voorkomen van secret door "***" (lege secret: ongewijzigd).
	maskSecret := func(s, secret string) string {
		if secret == "" {
			return s
		}
		return strings.ReplaceAll(s, secret, "***")
	}

	// genPassword maakt een wachtwoord van passwordLen tekens uit passwordAlphabet met crypto/rand.
	// Geen klok of willekeur in tests nodig: dit is het enige plek waar willekeur hoort (wachtwoordgeneratie).
	genPassword := func() (string, error) {
		rnd := make([]byte, passwordLen)
		if _, err := rand.Read(rnd); err != nil {
			return "", err
		}
		out := make([]byte, passwordLen)
		for i := range out {
			out[i] = passwordAlphabet[int(rnd[i])%len(passwordAlphabet)]
		}
		return string(out), nil
	}

	// ensurePassword geeft het wachtwoord van cl; een nieuw wordt versleuteld in cl.PasswordCipher opgeslagen.
	ensurePassword := func(cl *dbclusters.Cluster) (string, error) {
		if cl.PasswordCipher != "" {
			return p.Sealer.Open(cl.PasswordCipher)
		}
		pw, err := genPassword()
		if err != nil {
			return "", err
		}
		ct, err := p.Sealer.Seal(pw)
		if err != nil {
			return "", err
		}
		cl.PasswordCipher = ct
		cl.UpdatedAt = p.Job.CreatedAt // geen klok in Params: tijd van de installatiejob
		if err := p.Clusters.UpdateCluster(ctx, cl); err != nil {
			return "", err
		}
		return pw, nil
	}

	// dbStatements bouwt de statements voor de rol en de database; namen worden gevalideerd en tussen dubbele aanhalingstekens gezet.
	dbStatements := func(db, user, password string, roleExists, dbExists bool) ([]string, error) {
		if err := validateIdent("database", db); err != nil {
			return nil, err
		}
		if err := validateIdent("user", user); err != nil {
			return nil, err
		}
		if password == "" {
			return nil, fmt.Errorf("%w: password", ErrValidation)
		}
		for _, r := range password {
			if !strings.ContainsRune(passwordAlphabet, r) {
				return nil, fmt.Errorf("%w: password", ErrValidation)
			}
		}
		qdb := `"` + db + `"`
		quser := `"` + user + `"`
		verb := "CREATE"
		if roleExists {
			verb = "ALTER"
		}
		stmts := []string{fmt.Sprintf(`%s ROLE %s LOGIN PASSWORD '%s'`, verb, quser, password)}
		if !dbExists {
			stmts = append(stmts, fmt.Sprintf(`CREATE DATABASE %s OWNER %s`, qdb, quser))
		}
		return stmts, nil
	}

	// objectsExist controleert of de rol en de database al bestaan (PostgreSQL-placeholders $1).
	objectsExist := func(addr string, cl dbclusters.Cluster) (roleOK, dbOK bool, err error) {
		roleOK, err = p.SQL.Exists(ctx, addr, roleExistsSQL, cl.DBUser)
		if err != nil {
			return false, false, err
		}
		dbOK, err = p.SQL.Exists(ctx, addr, dbExistsSQL, cl.Database)
		return roleOK, dbOK, err
	}

	// markRunning zet het cluster op RUNNING (niets doen als het al zo is).
	markRunning := func() error {
		cur, err := p.Clusters.GetCluster(ctx, p.ClusterID)
		if err != nil {
			return err
		}
		if cur.Status == dbclusters.StatusRunning {
			return nil
		}
		if err := dbclusters.CheckTransition(cur.Status, dbclusters.StatusRunning); err != nil {
			return err
		}
		cur.Status = dbclusters.StatusRunning
		cur.UpdatedAt = p.Job.CreatedAt // geen klok in Params: tijd van de installatiejob
		if err := p.Clusters.UpdateCluster(ctx, &cur); err != nil {
			return err
		}
		log("info", "cluster is RUNNING")
		return nil
	}

	cl, err := p.Clusters.GetCluster(ctx, p.ClusterID)
	if err != nil {
		return err
	}
	if err := validateIdent("database", cl.Database); err != nil {
		return err
	}
	if err := validateIdent("user", cl.DBUser); err != nil {
		return err
	}
	nodes, err := readyNodes(ctx, p)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(stripCIDR(nodes[0].IP), strconv.Itoa(ysqlPort))
	pw, err := ensurePassword(&cl)
	if err != nil {
		return err
	}
	roleExists, dbExists, err := objectsExist(addr, cl)
	if err != nil {
		return fmt.Errorf("check database and user: %s", maskSecret(err.Error(), pw))
	}
	stmts, err := dbStatements(cl.Database, cl.DBUser, pw, roleExists, dbExists)
	if err != nil {
		return err
	}
	for _, s := range stmts {
		if err := p.SQL.Exec(ctx, addr, s); err != nil {
			return fmt.Errorf("create database and user: %s", maskSecret(err.Error(), pw))
		}
	}
	roleOK, dbOK, err := objectsExist(addr, cl)
	if err != nil {
		return fmt.Errorf("verify database and user: %s", maskSecret(err.Error(), pw))
	}
	if !roleOK || !dbOK {
		return errors.New("database or user missing after creation")
	}
	log("info", fmt.Sprintf("database %s and user %s ready on %s", cl.Database, cl.DBUser, addr))
	return markRunning()
}
