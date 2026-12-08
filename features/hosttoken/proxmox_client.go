package hosttoken

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fosyx-platform/features/hosts"
)

// ProxmoxClient is de echte AdminClient over HTTPS (Proxmox API onder <BaseURL>/api2/json).
// Alleen standaardbibliotheek. Geeft NOOIT iets uit spec (wachtwoord, token, ticket) door aan logs of foutteksten.
type ProxmoxClient struct {
	spec   ClientSpec
	http   *http.Client
	ticket string // PVEAuthCookie na wachtwoordaanmelding
	csrf   string // CSRFPreventionToken
}

// WithDefaultRealm vult een gebruikersnaam zonder realm aan met "@pam" ("root" -> "root@pam"). Bevat de naam al een "@"
// (bv. "root@pam", "beheer@pve"), dan blijft hij ongewijzigd. Spaties aan de rand worden verwijderd; leeg blijft leeg.
func WithDefaultRealm(user string) string {
	user = strings.TrimSpace(user)
	if user == "" || strings.Contains(user, "@") {
		return user
	}
	return user + "@pam"
}

// NewProxmoxClient bouwt de client met de gedeelde constructor hosts.NewPinnedHTTPClient (timeout 20 s) en
// verifyPeer(spec.TrustFingerprint) als eigen certificaatcontrole (zo kan de vingerafdruk worden vastgelegd).
// De beheerder zonder realm krijgt @pam (WithDefaultRealm).
func NewProxmoxClient(spec ClientSpec) *ProxmoxClient {
	spec.AdminUser = WithDefaultRealm(spec.AdminUser)
	return &ProxmoxClient{spec: spec, http: hosts.NewPinnedHTTPClient(20*time.Second, verifyPeer(spec.TrustFingerprint))}
}

// verifyPeer geeft een VerifyPeerCertificate-functie: (1) probeer de keten van rawCerts[0] (met de rest als tussen-
// certificaten) te verifiëren tegen de systeemroots (x509.Verify); lukt dat, return nil. (2) Anders: is trust niet leeg en
// NormalizeFingerprint(FormatFingerprint(rawCerts[0])) == NormalizeFingerprint(trust), return nil (alleen dit certificaat).
// (3) Anders return CertError{Fingerprint: FormatFingerprint(rawCerts[0])}.
func verifyPeer(trust string) func(raw [][]byte, chains [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
		if len(rawCerts) == 0 {
			return CertError{}
		}

		if leaf, err := x509.ParseCertificate(rawCerts[0]); err == nil {
			inter := x509.NewCertPool()
			for _, der := range rawCerts[1:] {
				if c, perr := x509.ParseCertificate(der); perr == nil {
					inter.AddCert(c)
				}
			}
			if _, verr := leaf.Verify(x509.VerifyOptions{Intermediates: inter}); verr == nil {
				return nil
			}
		}

		fp := FormatFingerprint(rawCerts[0])
		if trust != "" && NormalizeFingerprint(fp) == NormalizeFingerprint(trust) {
			return nil
		}

		return CertError{Fingerprint: fp}
	}
}

// do voert één Proxmox-aanroep uit: method, pad onder /api2/json (bv. "/access/users"), optionele formuliervelden
// (application/x-www-form-urlencoded; bij GET niets) en leest data uit {"data": ...} in out (mag nil). Header:
// "Authorization: PVEAPIToken=<AdminToken>" als AdminToken gevuld is, anders cookie "PVEAuthCookie=<ticket>" en voor
// niet-GET ook header "CSRFPreventionToken: <csrf>". Foutvertaling (zonder geheimen in de tekst):
// CertError (errors.As, ook ingepakt in url.Error) => teruggeven; netwerkfout/time-out => ErrHostUnreachable;
// HTTP-status via mapStatus (401 => ErrAdminLogin, andere niet-2xx => UnexpectedStatusError, is ErrProxmoxFailed).
// Een 2xx met onleesbare JSON => ErrProxmoxFailed.
func (c *ProxmoxClient) do(ctx context.Context, method, path string, form map[string]string, out any) error {
	var body io.Reader
	if method != http.MethodGet {
		v := url.Values{}
		for k, val := range form {
			v.Set(k, val)
		}
		body = strings.NewReader(v.Encode())
	}

	// Hersteld: hosts.NewRequest zodat de Host-header geen standaardpoort (":443") bevat.
	req, err := hosts.NewRequest(ctx, method, c.spec.BaseURL+"/api2/json"+path, body)
	if err != nil {
		return ErrProxmoxFailed
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if c.spec.AdminToken != "" {
		req.Header.Set("Authorization", "PVEAPIToken="+c.spec.AdminToken)
	} else {
		req.AddCookie(&http.Cookie{Name: "PVEAuthCookie", Value: c.ticket})
		if method != http.MethodGet {
			req.Header.Set("CSRFPreventionToken", c.csrf)
		}
	}

	resp, err := c.http.Do(req)
	if err != nil {
		var ce CertError
		if errors.As(err, &ce) {
			return ce
		}
		return ErrHostUnreachable
	}
	defer resp.Body.Close()

	if err := mapStatus(resp.StatusCode); err != nil {
		return err
	}

	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return ErrProxmoxFailed
	}
	if out == nil {
		return nil
	}
	if len(env.Data) == 0 {
		return ErrProxmoxFailed
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return ErrProxmoxFailed
	}
	return nil
}

// Authenticate: met AdminToken: GET /version om te controleren (401/403 => ErrAdminLogin). Anders POST /access/ticket met
// username en password; antwoord data{ticket, CSRFPreventionToken} bewaren; een 401 of ontbrekend ticket => ErrAdminLogin.
// Andere statussen via mapStatus. do() stuurt voor /access/ticket geen cookie (deze functie doet het zelf).
func (c *ProxmoxClient) Authenticate(ctx context.Context) error {
	send := func(req *http.Request) (*http.Response, error) {
		resp, err := c.http.Do(req)
		if err != nil {
			var ce CertError
			if errors.As(err, &ce) {
				return nil, ce
			}
			return nil, ErrHostUnreachable
		}
		return resp, nil
	}

	if c.spec.AdminToken != "" {
		req, err := hosts.NewRequest(ctx, http.MethodGet, c.spec.BaseURL+"/api2/json/version", nil)
		if err != nil {
			return ErrProxmoxFailed
		}
		req.Header.Set("Authorization", "PVEAPIToken="+c.spec.AdminToken)
		resp, err := send(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusForbidden {
			return ErrAdminLogin
		}
		return mapStatus(resp.StatusCode)
	}

	form := url.Values{}
	form.Set("username", c.spec.AdminUser)
	form.Set("password", c.spec.AdminPassword)
	req, err := hosts.NewRequest(ctx, http.MethodPost, c.spec.BaseURL+"/api2/json/access/ticket", strings.NewReader(form.Encode()))
	if err != nil {
		return ErrProxmoxFailed
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := send(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := mapStatus(resp.StatusCode); err != nil {
		return err
	}

	var env struct {
		Data struct {
			Ticket string `json:"ticket"`
			CSRF   string `json:"CSRFPreventionToken"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return ErrProxmoxFailed
	}
	if env.Data.Ticket == "" {
		return ErrAdminLogin
	}
	c.ticket = env.Data.Ticket
	c.csrf = env.Data.CSRF
	return nil
}

// userExists: GET /access/users; staat userID (veld "userid") in de lijst?
func (c *ProxmoxClient) userExists(ctx context.Context, userID string) (bool, error) {
	var users []struct {
		UserID string `json:"userid"`
	}
	if err := c.do(ctx, http.MethodGet, "/access/users", nil, &users); err != nil {
		return false, err
	}
	for _, u := range users {
		if u.UserID == userID {
			return true, nil
		}
	}
	return false, nil
}

// EnsureUser: bestaat userID al (userExists), doe niets; anders POST /access/users {userid}.
func (c *ProxmoxClient) EnsureUser(ctx context.Context, userID string) error {
	ok, err := c.userExists(ctx, userID)
	if err != nil || ok {
		return err
	}
	return c.do(ctx, http.MethodPost, "/access/users", map[string]string{"userid": userID}, nil)
}

// EnsureRole: GET /access/roles (elk item {roleid, privs} met privs als kommalijst). Bestaat de rol niet: POST
// /access/roles {roleid, privs: komma-lijst van privs}. Bestaat hij wel: PUT /access/roles/{role} {privs: ALLE privs
// = bestaande rechten + ontbrekende uit privs, geen dubbelen} (role modify; zo gaat er geen recht verloren).
func (c *ProxmoxClient) EnsureRole(ctx context.Context, role string, privs []string) error {
	var roles []struct {
		RoleID string `json:"roleid"`
		Privs  string `json:"privs"`
	}
	if err := c.do(ctx, http.MethodGet, "/access/roles", nil, &roles); err != nil {
		return err
	}
	for _, r := range roles {
		if r.RoleID != role {
			continue
		}
		seen := map[string]bool{}
		var all []string
		add := func(p string) {
			p = strings.TrimSpace(p)
			if p != "" && !seen[p] {
				seen[p] = true
				all = append(all, p)
			}
		}
		for _, p := range strings.Split(r.Privs, ",") {
			add(p)
		}
		for _, p := range privs {
			add(p)
		}
		return c.do(ctx, http.MethodPut, "/access/roles/"+url.PathEscape(role), map[string]string{"privs": strings.Join(all, ",")}, nil)
	}
	return c.do(ctx, http.MethodPost, "/access/roles", map[string]string{"roleid": role, "privs": strings.Join(privs, ",")}, nil)
}

// SetACL: PUT /access/acl {path, roles: role, users: userID, propagate: "1"}. Idempotent bij Proxmox.
func (c *ProxmoxClient) SetACL(ctx context.Context, path, role, userID string) error {
	return c.do(ctx, http.MethodPut, "/access/acl", map[string]string{
		"path":      path,
		"roles":     role,
		"users":     userID,
		"propagate": "1",
	}, nil)
}

// TokenExists: bestaat de gebruiker niet (userExists), dan bestaat het token niet: return false zonder
// GET /access/users/{userID}/token aan te roepen (Proxmox antwoordt daarop met HTTP 500). Anders
// GET /access/users/{userID}/token; staat tokenName (veld "tokenid") erin => true.
func (c *ProxmoxClient) TokenExists(ctx context.Context, userID, tokenName string) (bool, error) {
	ok, err := c.userExists(ctx, userID)
	if err != nil || !ok {
		return false, err
	}
	var tokens []struct {
		TokenID string `json:"tokenid"`
	}
	path := "/access/users/" + url.PathEscape(userID) + "/token"
	if err := c.do(ctx, http.MethodGet, path, nil, &tokens); err != nil {
		return false, err
	}
	for _, t := range tokens {
		if t.TokenID == tokenName || strings.HasSuffix(t.TokenID, "!"+tokenName) {
			return true, nil
		}
	}
	return false, nil
}

// DeleteToken: DELETE /access/users/{userID}/token/{tokenName}.
func (c *ProxmoxClient) DeleteToken(ctx context.Context, userID, tokenName string) error {
	path := "/access/users/" + url.PathEscape(userID) + "/token/" + url.PathEscape(tokenName)
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// CreateToken: POST /access/users/{userID}/token/{tokenName} {privsep: "0"}; antwoord data{value} is het geheim.
// Leeg geheim => ErrProxmoxFailed.
func (c *ProxmoxClient) CreateToken(ctx context.Context, userID, tokenName string) (string, error) {
	path := "/access/users/" + url.PathEscape(userID) + "/token/" + url.PathEscape(tokenName)
	var out struct {
		Value string `json:"value"`
	}
	if err := c.do(ctx, http.MethodPost, path, map[string]string{"privsep": "0"}, &out); err != nil {
		return "", err
	}
	if out.Value == "" {
		return "", ErrProxmoxFailed
	}
	return out.Value, nil
}

// VerifyToken: GET /version met alleen "Authorization: PVEAPIToken=<tokenID>=<secret>" (geen cookie, geen beheerdersgegevens);
// 2xx => nil, anders een fout. Gebruikt dezelfde TLS-instellingen (vingerafdruk). Mag niet de beheerdersheaders van do() gebruiken.
func (c *ProxmoxClient) VerifyToken(ctx context.Context, tokenID, secret string) error {
	req, err := hosts.NewRequest(ctx, http.MethodGet, c.spec.BaseURL+"/api2/json/version", nil)
	if err != nil {
		return ErrProxmoxFailed
	}
	req.Header.Set("Authorization", "PVEAPIToken="+tokenID+"="+secret)

	resp, err := c.http.Do(req)
	if err != nil {
		var ce CertError
		if errors.As(err, &ce) {
			return ce
		}
		return ErrHostUnreachable
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return ErrProxmoxFailed
	}
	return nil
}
