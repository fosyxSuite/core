package installs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fosyx-platform/features/hosts"
)

// ProxmoxProvisioner is de echte Provisioner: praat met de Proxmox VE API (https://<host>:8006/api2/json) met een
// API-token. Aanname: de module is een kant-en-klaar LXC-sjabloon (spec.Template); Proxmox kan geen commando's in een LXC
// uitvoeren, dus "installeren" stelt alleen de containerconfiguratie af. Alleen de eerste node van de host wordt gebruikt.
type ProxmoxProvisioner struct {
	Client      *http.Client                                     // alleen voor tests; nil = gedeelde client die Conn.SkipTLSVerify volgt (hosts.ClientFor)
	Sleep       func(ctx context.Context, d time.Duration) error // wachttijd tussen taakpolls (SleepCtx; tests geven een nep)
	PollEvery   time.Duration                                    // standaard 1 s
	TaskTimeout time.Duration                                    // standaard 5 min; maxPolls = TaskTimeout / PollEvery
}

// NewProxmoxProvisioner maakt een provisioner; zonder client (nil) kiest elke aanroep de gedeelde client per host.
func NewProxmoxProvisioner(client *http.Client) *ProxmoxProvisioner {
	return &ProxmoxProvisioner{Client: client, Sleep: SleepCtx, PollEvery: time.Second, TaskTimeout: 5 * time.Minute}
}

// firstNode geeft de naam van de eerste node (GET /nodes); geen node: hosts.ErrHostUnreachable.
func (p *ProxmoxProvisioner) firstNode(ctx context.Context, c hosts.Conn) (string, error) {
	var nodes []struct {
		Node string `json:"node"`
	}
	if err := p.do(ctx, c, http.MethodGet, "/nodes", nil, &nodes); err != nil {
		return "", err
	}
	if len(nodes) == 0 || nodes[0].Node == "" {
		return "", hosts.ErrHostUnreachable
	}
	return nodes[0].Node, nil
}

// do doet één verzoek naar c.Address + "/api2/json" + path met de header Authorization = hosts.AuthHeader(c). Bij POST
// en PUT gaat form als body (application/x-www-form-urlencoded); bij GET en DELETE als query. De client komt van
// hosts.ClientFor(p.Client, c, hosts.CheckTimeout) en het verzoek gaat via hosts.DoProxmox: een certificaatfout geeft
// hosts.ErrCertInvalid, een andere transportfout hosts.ErrHostUnreachable. 401 en 403 geven hosts.ErrTokenInvalid; een andere
// niet-2xx status fmt.Errorf("proxmox: status %d", code). Is out niet nil: decodeer {"data": <out>} (maximaal 4 MB).
// Het token verschijnt nooit in een foutmelding.
func (p *ProxmoxProvisioner) do(ctx context.Context, c hosts.Conn, method, path string, form url.Values, out any) error {
	const maxBody = 4 << 20

	isForm := method == http.MethodPost || method == http.MethodPut
	var body io.Reader
	if isForm {
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, c.Address+"/api2/json"+path, body)
	if err != nil {
		return fmt.Errorf("proxmox: ongeldig verzoek")
	}
	if isForm {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else if len(form) > 0 {
		req.URL.RawQuery = form.Encode()
	}
	req.Header.Set("Authorization", hosts.AuthHeader(c))

	resp, err := hosts.DoProxmox(hosts.ClientFor(p.Client, c, hosts.CheckTimeout), req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return hosts.ErrTokenInvalid
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return fmt.Errorf("proxmox: status %d", resp.StatusCode)
	}

	if out == nil {
		return nil
	}

	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&env); err != nil {
		return fmt.Errorf("proxmox: %v", err)
	}
	if len(env.Data) == 0 {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("proxmox: %v", err)
	}
	return nil
}

// waitTask wacht tot de Proxmox-taak upid op node klaar is: hoogstens maxPolls = TaskTimeout / PollEvery keer
// (minstens 1) GET "/nodes/"+node+"/tasks/"+url.PathEscape(upid)+"/status" met data {"status","exitstatus"}. Status
// "stopped" en exitstatus "OK": nil. "stopped" met een andere exitstatus: fmt.Errorf("proxmox-taak mislukt: %s",
// exitstatus). Status "running": p.Sleep(ctx, p.PollEvery) (een fout van Sleep teruggeven) en opnieuw. Na maxPolls polls
// nog "running": fmt.Errorf("proxmox-taak: time-out na %s", p.TaskTimeout). Fouten van do ongewijzigd teruggeven.
func (p *ProxmoxProvisioner) waitTask(ctx context.Context, c hosts.Conn, node, upid string) error {
	maxPolls := 1
	if p.PollEvery > 0 {
		if n := int(p.TaskTimeout / p.PollEvery); n > 1 {
			maxPolls = n
		}
	}
	path := "/nodes/" + node + "/tasks/" + url.PathEscape(upid) + "/status"
	for i := 0; i < maxPolls; i++ {
		var st struct {
			Status     string `json:"status"`
			ExitStatus string `json:"exitstatus"`
		}
		if err := p.do(ctx, c, http.MethodGet, path, nil, &st); err != nil {
			return err
		}
		switch st.Status {
		case "stopped":
			if st.ExitStatus == "OK" {
				return nil
			}
			return fmt.Errorf("proxmox-taak mislukt: %s", st.ExitStatus)
		case "running":
			if i < maxPolls-1 {
				if err := p.Sleep(ctx, p.PollEvery); err != nil {
					return err
				}
			}
		}
	}
	return fmt.Errorf("proxmox-taak: time-out na %s", p.TaskTimeout)
}

// Create maakt de LXC-container (niet gestart). (1) node, err := p.firstNode(ctx, c); fout: return 0, err. (2) GET
// "/cluster/nextid" met data als tekst ("105"); strconv.ParseInt; fout of <= 0: return 0, fout. (3) form: vmid,
// ostemplate=spec.Template, hostname=spec.Hostname, cores, memory=spec.MemoryMB, rootfs=fmt.Sprintf("%s:%d",
// spec.Storage, spec.DiskGB), net0="name=eth0,bridge="+spec.Bridge+",ip=dhcp", unprivileged=1, start=0, onboot=1,
// description=spec.Description, tags="fosyx". (4) POST "/nodes/"+node+"/lxc" met data = UPID (tekst); fout: return 0, err.
// (5) err = p.waitTask(ctx, c, node, upid); fout: return vmid, err (het vmid is toegewezen, dus de aanroeper kan opruimen).
// return vmid, nil.
func (p *ProxmoxProvisioner) Create(ctx context.Context, c hosts.Conn, spec ProvisionSpec) (int64, error) {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return 0, err
	}

	var raw json.RawMessage
	if err := p.do(ctx, c, http.MethodGet, "/cluster/nextid", nil, &raw); err != nil {
		return 0, err
	}
	vmid, err := strconv.ParseInt(strings.Trim(strings.TrimSpace(string(raw)), `"`), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("proxmox: ongeldig vmid: %v", err)
	}
	if vmid <= 0 {
		return 0, fmt.Errorf("proxmox: ongeldig vmid: %d", vmid)
	}

	form := url.Values{}
	form.Set("vmid", strconv.FormatInt(vmid, 10))
	form.Set("ostemplate", spec.Template)
	form.Set("hostname", spec.Hostname)
	form.Set("cores", strconv.Itoa(spec.Cores))
	form.Set("memory", strconv.Itoa(spec.MemoryMB))
	form.Set("rootfs", fmt.Sprintf("%s:%d", spec.Storage, spec.DiskGB))
	form.Set("net0", "name=eth0,bridge="+spec.Bridge+",ip=dhcp")
	form.Set("unprivileged", "1")
	form.Set("start", "0")
	form.Set("onboot", "1")
	form.Set("description", spec.Description)
	form.Set("tags", "fosyx")

	var upid string
	if err := p.do(ctx, c, http.MethodPost, "/nodes/"+node+"/lxc", form, &upid); err != nil {
		return 0, err
	}

	if err := p.waitTask(ctx, c, node, upid); err != nil {
		return vmid, err
	}
	return vmid, nil
}

// Install stelt de configuratie af: PUT "/nodes/"+node+"/lxc/"+vmid+"/config" met form description=spec.Description,
// onboot=1, tags="fosyx" (synchroon, data null; geen taak om op te wachten). Fouten van firstNode en do teruggeven.
func (p *ProxmoxProvisioner) Install(ctx context.Context, c hosts.Conn, vmid int64, spec ProvisionSpec) error {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return err
	}
	form := url.Values{}
	form.Set("description", spec.Description)
	form.Set("onboot", "1")
	form.Set("tags", "fosyx")
	return p.do(ctx, c, http.MethodPut, "/nodes/"+node+"/lxc/"+strconv.FormatInt(vmid, 10)+"/config", form, nil)
}

// Start start de container: POST "/nodes/"+node+"/lxc/"+vmid+"/status/start" met data = UPID, daarna waitTask.
func (p *ProxmoxProvisioner) Start(ctx context.Context, c hosts.Conn, vmid int64) error {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return err
	}
	var upid string
	if err := p.do(ctx, c, http.MethodPost, "/nodes/"+node+"/lxc/"+strconv.FormatInt(vmid, 10)+"/status/start", nil, &upid); err != nil {
		return err
	}
	return p.waitTask(ctx, c, node, upid)
}

// Address geeft "http://<ip>:<ModulePort>": GET "/nodes/"+node+"/lxc/"+vmid+"/interfaces" met data een lijst
// {"name","inet"} (inet is "10.0.0.5/24", kan ontbreken). Neem de eerste interface met name != "lo" en een niet-lege
// inet, haal "/<masker>" eraf. Geen enkel adres: een gewone fout "nog geen IP-adres" (de health-check probeert opnieuw).
func (p *ProxmoxProvisioner) Address(ctx context.Context, c hosts.Conn, vmid int64) (string, error) {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return "", err
	}
	var ifaces []struct {
		Name string `json:"name"`
		Inet string `json:"inet"`
	}
	path := fmt.Sprintf("/nodes/%s/lxc/%d/interfaces", node, vmid)
	if err := p.do(ctx, c, http.MethodGet, path, nil, &ifaces); err != nil {
		return "", err
	}
	for _, i := range ifaces {
		if i.Name == "lo" || i.Inet == "" {
			continue
		}
		ip, _, _ := strings.Cut(i.Inet, "/")
		if ip == "" {
			continue
		}
		return fmt.Sprintf("http://%s:%d", ip, ModulePort), nil
	}
	return "", errors.New("nog geen IP-adres")
}

// Delete stopt en verwijdert de container. (1) node via firstNode. (2) GET ".../lxc/<vmid>/status/current": geeft do een
// gewone fout (dus niet hosts.ErrTokenInvalid, hosts.ErrHostUnreachable of hosts.ErrCertInvalid) dan bestaat de container niet:
// return nil. (3) POST ".../status/stop" en waitTask; fouten hiervan negeren (hij kan al gestopt zijn). (4) DELETE
// "/nodes/"+node+"/lxc/"+vmid met form purge=1 en destroy-unreferenced-disks=1 (data = UPID), daarna waitTask; fouten teruggeven.
func (p *ProxmoxProvisioner) Delete(ctx context.Context, c hosts.Conn, vmid int64) error {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return err
	}
	base := "/nodes/" + node + "/lxc/" + strconv.FormatInt(vmid, 10)

	if err := p.do(ctx, c, http.MethodGet, base+"/status/current", nil, nil); err != nil {
		if errors.Is(err, hosts.ErrTokenInvalid) || errors.Is(err, hosts.ErrHostUnreachable) || errors.Is(err, hosts.ErrCertInvalid) {
			return err
		}
		return nil
	}

	var stopUPID string
	if err := p.do(ctx, c, http.MethodPost, base+"/status/stop", nil, &stopUPID); err == nil {
		_ = p.waitTask(ctx, c, node, stopUPID)
	}

	form := url.Values{}
	form.Set("purge", "1")
	form.Set("destroy-unreferenced-disks", "1")
	var upid string
	if err := p.do(ctx, c, http.MethodDelete, base, form, &upid); err != nil {
		return err
	}
	return p.waitTask(ctx, c, node, upid)
}

var _ Provisioner = (*ProxmoxProvisioner)(nil)
