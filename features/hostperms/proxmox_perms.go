package hostperms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"fosyx-platform/features/hosts"
	"io"
	"net/http"
	"net/url"
	"sort"
)

// ProxmoxPerms leest de rechten van het API-token via de Proxmox API.
type ProxmoxPerms struct {
	Client   *http.Client // alleen voor tests; nil = gedeelde client die Conn.SkipTLSVerify volgt (hosts.ClientFor)
	Insecure bool         // true (PROXMOX_INSECURE_TLS=1) slaat de certificaatcontrole voor alle hosts over
}

// NewProxmoxPerms maakt de lezer; insecure=true slaat TLS-controle over voor alle hosts (PROXMOX_INSECURE_TLS=1).
// Anders volgt de controle per host Conn.SkipTLSVerify.
func NewProxmoxPerms(insecure bool) *ProxmoxPerms {
	return &ProxmoxPerms{Insecure: insecure}
}

// Inspect leest met Authorization: hosts.AuthHeader(c) op c.Address:
//  1. GET /api2/json/access/permissions -> data is {pad: {recht: 1}}; Effective = unie van alle rechten met waarde 1
//     (gesorteerd, zonder dubbelen).
//  2. GET /api2/json/access/acl -> rijen {path, roleid, type, ugid}; Role = roleid van de eerste rij met ugid == c.TokenID
//     (voorkeur: path "/"). Kan de ACL niet gelezen worden of staat het token er niet in, dan Role "" (geen fout).
//  3. Is Role gevuld: GET /api2/json/access/roles/{Role} -> data {recht: 1}; RolePrivs = de rechten met waarde 1
//     (gesorteerd). Fout of leeg: RolePrivs nil.
//
// 401/403 op stap 1 geeft hosts.ErrTokenInvalid; een certificaatfout hosts.ErrCertInvalid, andere netwerkfouten
// hosts.ErrHostUnreachable (beide via hosts.DoProxmox) en andere statussen een gewone fout. Het token verschijnt
// nooit in een foutmelding of log. Waarden (1 of true) kunnen als getal of bool komen.
func (p *ProxmoxPerms) Inspect(ctx context.Context, c ConnLike) (PermInfo, error) {
	if p.Insecure {
		c.SkipTLSVerify = true
	}
	client := hosts.ClientFor(p.Client, c, InspectTimeout)

	// get doet een GET met de Authorization-header en decodeert het veld "data" in out.
	get := func(path string, out any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Address+"/api2/json"+path, nil)
		if err != nil {
			return errors.New("proxmox: verzoek maken mislukt")
		}
		req.Header.Set("Authorization", hosts.AuthHeader(c))
		resp, err := hosts.DoProxmox(client, req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return hosts.ErrTokenInvalid
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("proxmox: status %d", resp.StatusCode)
		}
		var env struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&env); err != nil {
			return fmt.Errorf("proxmox: ongeldige JSON: %w", err)
		}
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("proxmox: ongeldige data: %w", err)
		}
		return nil
	}

	// on is true bij waarde 1 (getal) of true (bool).
	on := func(v any) bool {
		switch x := v.(type) {
		case float64:
			return x == 1
		case bool:
			return x
		}
		return false
	}

	// onRights geeft de gesorteerde namen met waarde 1/true (nil als er geen zijn).
	onRights := func(m map[string]any) []string {
		var names []string
		for name, v := range m {
			if on(v) {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		return names
	}

	var info PermInfo

	// Stap 1: effectieve rechten van het token.
	var perms map[string]map[string]any
	if err := get("/access/permissions", &perms); err != nil {
		return PermInfo{}, err
	}
	union := map[string]bool{}
	for _, rights := range perms {
		for _, name := range onRights(rights) {
			union[name] = true
		}
	}
	for name := range union {
		info.Effective = append(info.Effective, name)
	}
	sort.Strings(info.Effective)

	// Stap 2: rol van het token uit de ACL. Fouten betekenen Role "" (geen fout).
	var acl []struct {
		Path   string `json:"path"`
		RoleID string `json:"roleid"`
		UgID   string `json:"ugid"`
	}
	if err := get("/access/acl", &acl); err == nil {
		best := -1
		for i, row := range acl {
			if row.UgID != c.TokenID {
				continue
			}
			if best < 0 || (row.Path == "/" && acl[best].Path != "/") {
				best = i
			}
		}
		if best >= 0 {
			info.Role = acl[best].RoleID
		}
	}

	// Stap 3: rechten van de rol. Fout of leeg geeft RolePrivs nil.
	if info.Role != "" {
		var role map[string]any
		if err := get("/access/roles/"+url.PathEscape(info.Role), &role); err == nil {
			info.RolePrivs = onRights(role)
		}
	}

	return info, nil
}

var _ PermSource = (*ProxmoxPerms)(nil)
