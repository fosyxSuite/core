package dbinstall

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"fosyx-platform/features/hosts"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Echte implementaties van de koppelingen (in tests nep: fake.go).

// pveTimeout is de time-out van één Proxmox-verzoek (de gedeelde client uit hosts.ClientFor).
const pveTimeout = 2 * time.Minute

// ProxmoxContainers voert de containeracties uit via de Proxmox-API met het token van de Core-host.
// Client is alleen voor tests; nil = gedeelde client die per host conn.SkipTLSVerify volgt (hosts.ClientFor).
type ProxmoxContainers struct{ Client *http.Client }

// Create maakt een LXC-container (POST /nodes/{node}/lxc) en wacht op de taak. Neem over uit features/installs/proxmox.go:
// ProxmoxProvisioner.firstNode, do, waitTask, Create (gebruik hosts.AuthHeader(c)); pas aan aan ContainerSpec: ostemplate =
// spec.Template, rootfs = "<Storage>:<DiskGB>", cores, memory, hostname, unprivileged=1, features nesting=1, onboot=1 en net0 =
// "name=eth0,bridge=<Bridge>,ip=<IP>" (+ ",gw=<Gateway>" als gezet). Het token verschijnt nooit in fouten.
func (c *ProxmoxContainers) Create(ctx context.Context, conn hostsConn, spec ContainerSpec) (int, error) {
	client := c.Client

	node, err := pveNode(ctx, client, conn)
	if err != nil {
		return 0, err
	}

	form := url.Values{}
	form.Set("vmid", strconv.Itoa(spec.VMID))
	form.Set("ostemplate", spec.Template)
	form.Set("hostname", spec.Hostname)
	form.Set("cores", strconv.Itoa(spec.VCPU))
	form.Set("memory", strconv.Itoa(spec.MemoryMB))
	form.Set("rootfs", fmt.Sprintf("%s:%d", spec.Storage, spec.DiskGB))
	net0 := "name=eth0,bridge=" + spec.Bridge + ",ip=" + spec.IP
	if spec.Gateway != "" {
		net0 += ",gw=" + spec.Gateway
	}
	form.Set("net0", net0)
	form.Set("unprivileged", "1")
	form.Set("features", "nesting=1")
	form.Set("start", "0")
	form.Set("onboot", "1")

	var upid string
	if err := pveDo(ctx, client, conn, http.MethodPost, "/nodes/"+node+"/lxc", form, &upid); err != nil {
		return 0, err
	}
	if err := pveWait(ctx, client, conn, node, upid, 5*time.Minute); err != nil {
		return spec.VMID, err
	}
	return spec.VMID, nil
}

// pveDo doet één Proxmox-verzoek naar conn.Address+"/api2/json"+path. POST: form als body; andere methoden: form als
// query. Bij out != nil wordt het veld data gedecodeerd. De client komt van hosts.ClientFor(client, conn, pveTimeout) en het
// verzoek gaat via hosts.DoProxmox: een certificaatfout geeft hosts.ErrCertInvalid, een andere transportfout
// hosts.ErrHostUnreachable. Het token verschijnt nooit in een fout.
func pveDo(ctx context.Context, client *http.Client, conn hostsConn, method, path string, form url.Values, out any) error {
	const maxBody = 4 << 20

	isForm := method == http.MethodPost
	var body io.Reader
	if isForm {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, conn.Address+"/api2/json"+path, body)
	if err != nil {
		return errors.New("proxmox: ongeldig verzoek")
	}
	if isForm {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else if len(form) > 0 {
		req.URL.RawQuery = form.Encode()
	}
	req.Header.Set("Authorization", hosts.AuthHeader(conn))

	resp, err := hosts.DoProxmox(hosts.ClientFor(client, conn, pveTimeout), req)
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

// pveNode geeft de naam van de eerste node (GET /nodes); geen node: hosts.ErrHostUnreachable.
func pveNode(ctx context.Context, client *http.Client, conn hostsConn) (string, error) {
	var nodes []struct {
		Node string `json:"node"`
	}
	if err := pveDo(ctx, client, conn, http.MethodGet, "/nodes", nil, &nodes); err != nil {
		return "", err
	}
	if len(nodes) == 0 || nodes[0].Node == "" {
		return "", hosts.ErrHostUnreachable
	}
	return nodes[0].Node, nil
}

// pveWait pollt de Proxmox-taak upid tot status "stopped". Exitstatus "OK" is succes; een andere exitstatus of
// overschrijden van timeout is een fout.
func pveWait(ctx context.Context, client *http.Client, conn hostsConn, node, upid string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	path := "/nodes/" + node + "/tasks/" + url.PathEscape(upid) + "/status"
	for {
		var st struct {
			Status     string `json:"status"`
			ExitStatus string `json:"exitstatus"`
		}
		if err := pveDo(ctx, client, conn, http.MethodGet, path, nil, &st); err != nil {
			return err
		}
		if st.Status == "stopped" {
			if st.ExitStatus == "OK" {
				return nil
			}
			return fmt.Errorf("proxmox-taak mislukt: %s", st.ExitStatus)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("proxmox-taak: time-out na %s", timeout)
		case <-time.After(time.Second):
		}
	}
}

// Do voert "start" (POST .../status/start) of "destroy" (stop indien nodig, dan DELETE /nodes/{node}/lxc/{vmid}?purge=1) uit en
// wacht op de taak. Neem over uit features/installs/proxmox.go: Start, Delete. Een niet-bestaande container bij destroy is geen fout.
func (c *ProxmoxContainers) Do(ctx context.Context, conn hostsConn, vmid int, op string) error {
	client := c.Client

	node, err := pveNode(ctx, client, conn)
	if err != nil {
		return err
	}
	base := "/nodes/" + node + "/lxc/" + strconv.Itoa(vmid)

	switch op {
	case "start":
		var upid string
		if err := pveDo(ctx, client, conn, http.MethodPost, base+"/status/start", nil, &upid); err != nil {
			return err
		}
		return pveWait(ctx, client, conn, node, upid, 5*time.Minute)

	case "destroy":
		if err := pveDo(ctx, client, conn, http.MethodGet, base+"/status/current", nil, nil); err != nil {
			if errors.Is(err, hosts.ErrTokenInvalid) || errors.Is(err, hosts.ErrHostUnreachable) || errors.Is(err, hosts.ErrCertInvalid) {
				return err
			}
			return nil
		}

		var stopUPID string
		if err := pveDo(ctx, client, conn, http.MethodPost, base+"/status/stop", nil, &stopUPID); err == nil {
			_ = pveWait(ctx, client, conn, node, stopUPID, 5*time.Minute)
		}

		form := url.Values{}
		form.Set("purge", "1")
		form.Set("destroy-unreferenced-disks", "1")
		var upid string
		if err := pveDo(ctx, client, conn, http.MethodDelete, base, form, &upid); err != nil {
			return err
		}
		return pveWait(ctx, client, conn, node, upid, 5*time.Minute)

	default:
		return errors.New("proxmox: onbekende operatie")
	}
}

// Wait pollt GET /nodes/{node}/tasks/{upid}/status tot status "stopped" met exitstatus "OK"; een andere exitstatus of het
// overschrijden van timeout is een fout. Neem over uit features/installs/proxmox.go: waitTask (pas de time-out aan).
func (c *ProxmoxContainers) Wait(ctx context.Context, conn hostsConn, upid string, timeout time.Duration) error {
	client := c.Client

	node, err := pveNode(ctx, client, conn)
	if err != nil {
		return err
	}
	return pveWait(ctx, client, conn, node, upid, timeout)
}

// HTTPGetter doet HTTP GET's naar de master-webserver van YugabyteDB.
type HTTPGetter struct{ Client *http.Client }

// Get geeft de body bij status 200, anders een fout. Neem over uit referentie/fosyxdbm/features/install/db_real.go: HTTPGetter.Get.
func (g HTTPGetter) Get(ctx context.Context, u string) ([]byte, error) {
	const maxBody = 4 << 20
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	c := g.Client
	if c == nil {
		c = http.DefaultClient
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d", u, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

// PGXAdmin voert SQL uit als beheerder op YSQL (pgx).
type PGXAdmin struct{}

// Exec voert één statement uit als beheerder op YSQL, via een korte verbinding die daarna sluit.
func (PGXAdmin) Exec(ctx context.Context, addr, query string) error {
	db, err := sql.Open("pgx", ysqlDSN(addr))
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, query)
	return err
}

// ysqlDSN geeft de verbindings-URL voor de beheerder (gebruiker en database "yugabyte", zonder TLS).
func ysqlDSN(addr string) string {
	u := url.URL{Scheme: "postgres", User: url.User("yugabyte"), Host: addr, Path: "/yugabyte",
		RawQuery: "sslmode=disable&connect_timeout=10"}
	return u.String()
}

// Exists voert een SELECT met parameters uit en zegt of er een rij is. Neem over uit db_real.go: PGXAdmin.Exists.
func (PGXAdmin) Exists(ctx context.Context, addr, query string, args ...any) (bool, error) {
	db, err := sql.Open("pgx", ysqlDSN(addr))
	if err != nil {
		return false, err
	}
	defer db.Close()
	var one int
	err = db.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// Release beschrijft waar het officiële tarball en zijn checksumbestand staan.
// SHA256URL is de naam van het checksumbestand (<url>.sha); de inhoud is SHA-1 (40 hex) of SHA-256 (64 hex).
type Release struct {
	URL       string
	SHA256URL string
}

// HTTPFetcher downloadt het tarball op de host (niet in de container). Fetch staat in fetch.go.
type HTTPFetcher struct {
	Client   *http.Client
	Releases map[string]Release
}

// tarballFileName geeft "yugabyte-<version>-linux-x86_64.tar.gz"; version moet ^[0-9]+(\.[0-9]+)*(-b[0-9]+)?$ zijn
// (bv. "2025.1.2.0-b110").
func tarballFileName(version string) (string, error) {
	ok, err := regexp.MatchString(`^[0-9]+(\.[0-9]+)*(-b[0-9]+)?$`, version)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("%w: versie %q", ErrValidation, version)
	}
	return "yugabyte-" + version + "-linux-x86_64.tar.gz", nil
}

// safeURL geeft de URL zonder query, fragment en gebruikersnaam.
func safeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "invalid url"
	}
	u.RawQuery, u.Fragment = "", ""
	u.User = nil
	return u.String()
}
