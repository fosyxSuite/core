package hosts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
)

// ProxmoxAPI is de echte Adapter: praat met de Proxmox VE API (https://<host>:8006/api2/json).
// Authenticatie: header "Authorization: PVEAPIToken=<TokenID>=<TokenSecret>".
type ProxmoxAPI struct {
	Client   *http.Client
	Insecure *http.Client // client zonder certificaatcontrole, voor Conn.SkipTLSVerify (zie proxmox_do.go)
}

// NewProxmoxAPI maakt clients met time-out CheckTimeout (via de gedeelde constructor). insecureTLS accepteert een zelfondertekend certificaat.
func NewProxmoxAPI(insecureTLS bool) *ProxmoxAPI {
	return &ProxmoxAPI{
		Client:   NewProxmoxHTTPClient(insecureTLS, CheckTimeout),
		Insecure: NewProxmoxHTTPClient(true, CheckTimeout),
	}
}

// authHeader is de waarde van de Authorization-header.
func authHeader(c Conn) string { return "PVEAPIToken=" + c.TokenID + "=" + c.TokenSecret }

// get doet GET c.Address + "/api2/json" + path en leest het veld "data" in out. Fouten: zie StatusError (401, 403, andere
// niet-2xx) en ClassifyTransportError (transport); nooit de ruwe tekst van een url.Error.
func (p *ProxmoxAPI) get(ctx context.Context, c Conn, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Address+"/api2/json"+path, nil)
	if err != nil {
		return fmt.Errorf("%w", ErrHostUnreachable)
	}
	req.Header.Set("Authorization", authHeader(c))
	resp, err := p.do(req, c)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if serr := StatusError(resp.StatusCode); serr != nil {
		return serr
	}
	env := struct {
		Data any `json:"data"`
	}{Data: out}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&env); err != nil {
		return fmt.Errorf("proxmox: %v", err)
	}
	return nil
}

// Check: GET /nodes; geen fout betekent dat het token werkt. Een lege nodelijst geeft ErrTokenForbidden (token zonder rechten).
func (p *ProxmoxAPI) Check(ctx context.Context, c Conn) error {
	var nodes []struct {
		Node string `json:"node"`
	}
	if err := p.get(ctx, c, "/nodes", &nodes); err != nil {
		return err
	}
	if len(nodes) == 0 {
		return ErrTokenForbidden
	}
	return nil
}

// Capacity voegt status, storage, network en rrddata van de gekozen node (nodeFor) samen.
func (p *ProxmoxAPI) Capacity(ctx context.Context, c Conn) (Snapshot, error) {
	node, err := p.nodeFor(ctx, c)
	if err != nil {
		return Snapshot{}, err
	}

	var st struct {
		CPU     float64 `json:"cpu"`
		CPUInfo struct {
			CPUs int `json:"cpus"`
		} `json:"cpuinfo"`
		Memory struct {
			Used  uint64 `json:"used"`
			Total uint64 `json:"total"`
		} `json:"memory"`
	}
	if err := p.get(ctx, c, "/nodes/"+node+"/status", &st); err != nil {
		return Snapshot{}, err
	}

	var rows []struct {
		Storage string `json:"storage"`
		Used    uint64 `json:"used"`
		Total   uint64 `json:"total"`
	}
	if err := p.get(ctx, c, "/nodes/"+node+"/storage", &rows); err != nil {
		return Snapshot{}, err
	}
	storage := make([]StorageInfo, 0, len(rows))
	for _, row := range rows {
		storage = append(storage, StorageInfo{Name: row.Storage, Used: row.Used, Total: row.Total})
	}

	var ifaces []struct {
		Iface  string `json:"iface"`
		Type   string `json:"type"`
		Active int    `json:"active"`
	}
	if err := p.get(ctx, c, "/nodes/"+node+"/network", &ifaces); err != nil {
		return Snapshot{}, err
	}
	network := make([]NetIface, 0, len(ifaces))
	bridge := -1
	for i, iface := range ifaces {
		status := "down"
		if iface.Active == 1 {
			status = "up"
		}
		if bridge < 0 && iface.Type == "bridge" {
			bridge = i
		}
		network = append(network, NetIface{Name: iface.Iface, Status: status})
	}

	var points []struct {
		NetIn  *float64 `json:"netin"`
		NetOut *float64 `json:"netout"`
	}
	if err := p.get(ctx, c, "/nodes/"+node+"/rrddata?timeframe=hour", &points); err != nil {
		return Snapshot{}, err
	}
	var sumIn, sumOut float64
	for _, pt := range points {
		if pt.NetIn != nil {
			sumIn += *pt.NetIn
		}
		if pt.NetOut != nil {
			sumOut += *pt.NetOut
		}
	}
	if len(network) > 0 {
		if bridge < 0 {
			bridge = 0
		}
		network[bridge].RxBytes = uint64(math.Round(sumIn * 60))
		network[bridge].TxBytes = uint64(math.Round(sumOut * 60))
	}

	return Snapshot{
		CPU: CPUInfo{
			Cores:    st.CPUInfo.CPUs,
			UsagePct: math.Round(st.CPU*100*10) / 10,
		},
		Memory:  MemInfo{Used: st.Memory.Used, Total: st.Memory.Total},
		Storage: storage,
		Network: network,
	}, nil
}

// Containers: GET /nodes/{node}/lxc van de gekozen node (nodeFor).
func (p *ProxmoxAPI) Containers(ctx context.Context, c Conn) ([]Container, error) {
	node, err := p.nodeFor(ctx, c)
	if err != nil {
		return nil, err
	}

	var rows []struct {
		ID        int64   `json:"vmid"`
		Name      string  `json:"name"`
		Status    string  `json:"status"`
		CPU       float64 `json:"cpu"`
		MemUsed   uint64  `json:"mem"`
		MemTotal  uint64  `json:"maxmem"`
		DiskUsed  uint64  `json:"disk"`
		DiskTotal uint64  `json:"maxdisk"`
	}
	if err := p.get(ctx, c, "/nodes/"+node+"/lxc", &rows); err != nil {
		return nil, err
	}
	containers := make([]Container, 0, len(rows))
	for _, row := range rows {
		containers = append(containers, Container{
			ID:        row.ID,
			Name:      row.Name,
			Status:    row.Status,
			CPUPct:    math.Round(row.CPU*100*10) / 10,
			MemUsed:   row.MemUsed,
			MemTotal:  row.MemTotal,
			DiskUsed:  row.DiskUsed,
			DiskTotal: row.DiskTotal,
		})
	}
	return containers, nil
}

var _ Adapter = (*ProxmoxAPI)(nil)
