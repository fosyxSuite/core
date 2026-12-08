package dbinstall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fosyx-platform/features/hosts"
)

// SSHContainers is ProxmoxContainers met de publieke SSH-sleutel van Core bij het aanmaken. Do en Wait komen van ProxmoxContainers.
type SSHContainers struct {
	*ProxmoxContainers
	PublicKey string // authorized_keys-regel (dbpct.SSHIdentity.PublicLine)
}

// Create doet hetzelfde als ProxmoxContainers.Create maar zet ook form "ssh-public-keys" (alleen als gevuld).
func (c SSHContainers) Create(ctx context.Context, conn hostsConn, spec ContainerSpec) (int, error) {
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
	if c.PublicKey != "" {
		form.Set("ssh-public-keys", c.PublicKey)
	}

	var upid string
	if err := pveDo(ctx, client, conn, http.MethodPost, "/nodes/"+node+"/lxc", form, &upid); err != nil {
		return 0, err
	}
	if err := pveWait(ctx, client, conn, node, upid, 5*time.Minute); err != nil {
		return spec.VMID, err
	}
	return spec.VMID, nil
}

// Interfaces geeft de data van GET /nodes/{node}/lxc/{vmid}/interfaces.
func (c *ProxmoxContainers) Interfaces(ctx context.Context, conn hostsConn, vmid int) ([]byte, error) {
	client := c.Client

	node, err := pveNode(ctx, client, conn)
	if err != nil {
		return nil, err
	}

	var data json.RawMessage
	path := "/nodes/" + node + "/lxc/" + strconv.Itoa(vmid) + "/interfaces"
	if err := pveDo(ctx, client, conn, http.MethodGet, path, nil, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// pickIPv4 geeft het eerste IPv4-adres (zonder /prefix) van een interface die niet "lo" heet en niet met "127." begint;
// ongeldige JSON of geen adres geeft "". (Eigen versie: dbpct.PickIPv4 is daar nog een stub.)
func pickIPv4(raw []byte) string {
	var ifs []struct {
		Name string `json:"name"`
		Inet string `json:"inet"`
	}
	if err := json.Unmarshal(raw, &ifs); err != nil {
		return ""
	}
	for _, i := range ifs {
		if i.Name == "lo" || i.Inet == "" {
			continue
		}
		ip, _, _ := strings.Cut(i.Inet, "/")
		ip = strings.TrimSpace(ip)
		if ip == "" || strings.HasPrefix(ip, "127.") {
			continue
		}
		return ip
	}
	return ""
}

// IPResolver geeft het IP van een container en wacht erop. Sleep nil = time.Sleep.
type IPResolver struct {
	PC    *ProxmoxContainers
	Sleep func(time.Duration)
}

// IP wacht op het IP-adres van container vmid (poll elke 2 s, maximaal 120 s); de fout is dan "geen IP-adres na 120 s".
func (r IPResolver) IP(ctx context.Context, conn hosts.Conn, vmid int) (string, error) {
	sleep := r.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	const (
		interval = 2 * time.Second
		maxWait  = 120 * time.Second
	)
	var waited time.Duration
	var lastErr error
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		raw, err := r.PC.Interfaces(ctx, conn, vmid)
		if err == nil {
			if ip := pickIPv4(raw); ip != "" {
				return ip, nil
			}
		} else {
			lastErr = err
		}
		if waited >= maxWait {
			_ = lastErr
			return "", errors.New("geen IP-adres na 120 s")
		}
		sleep(interval)
		waited += interval
	}
}

var _ Containers = SSHContainers{}
