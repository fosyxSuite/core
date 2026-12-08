// Command proxmoxaccept doorloopt de Proxmox-acceptatieflow tegen een draaiende Core, ingelogd als admin.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"fosyx-platform/features/testenv"
)

// Vaste namen van de acceptatietest. Alleen hiermee mag de test iets aanmaken of verwijderen.
const (
	HostName       = "acceptatie-proxmox"
	AcceptUser     = "fosyx@pve"
	AcceptTokenNam = "acceptatie"
	AcceptTokenID  = "fosyx@pve!acceptatie"
	AcceptPrefix   = "dt-accept-"
	ClusterName    = "dt-accept-db"
)

// Deps bundelt alles wat Run van buiten nodig heeft (testbaar).
type Deps struct {
	Getenv   func(string) string
	ReadFile func(string) ([]byte, error)
	Client   *http.Client  // verzoeken aan Core
	PVE      *http.Client  // rechtstreekse verzoeken aan de Proxmox-testserver (nil = Client)
	BaseURL  string        // bv. http://127.0.0.1:8080, zonder slash op het eind
	RunID    string        // uniek per run; voor de idempotency_key
	Poll     time.Duration // tijd tussen operatie-controles (0 = 5 s)
	MaxWait  time.Duration // maximale wachttijd op de operatie (0 = 20 minuten)
}

// withDefaults vult lege Deps-velden aan.
func (d Deps) withDefaults() Deps {
	if d.PVE == nil {
		d.PVE = d.Client
	}
	if d.Poll == 0 {
		d.Poll = 5 * time.Second
	}
	if d.MaxWait == 0 {
		d.MaxWait = 20 * time.Minute
	}
	if d.RunID == "" {
		d.RunID = "run"
	}
	return d
}

// Session is een ingelogde verbinding met Core.
type Session struct {
	Deps  Deps
	Token string
}

// Token-gegevens uit token-setup.
type TokenPair struct {
	ID     string
	Secret string
}

// Secrets verzamelt waarden die nooit in de uitvoer mogen komen.
type Secrets struct{ list []string }

// Add voegt niet-lege geheimen toe.
func (s *Secrets) Add(v ...string) {
	for _, x := range v {
		if x != "" {
			s.list = append(s.list, x)
		}
	}
}

// redactWriter vervangt elk geheim in de uitvoer door ***.
type redactWriter struct {
	W io.Writer
	S *Secrets
}

func (r *redactWriter) Write(p []byte) (int, error) {
	text := string(p)
	for _, sec := range r.S.list {
		text = strings.ReplaceAll(text, sec, "***")
	}
	if _, err := io.WriteString(r.W, text); err != nil {
		return 0, err
	}
	return len(p), nil
}

var fingerprintRe = regexp.MustCompile(`(?:[0-9A-Fa-f]{2}:){31}[0-9A-Fa-f]{2}`)

// FindAdminAccount zoekt het eerste account met rol "admin" in TEST_ACCOUNTS (op rol, nooit op naam).
func FindAdminAccount(testAccounts string) (user, password string, ok bool) {
	for _, item := range strings.Split(testAccounts, ",") {
		parts := strings.Split(strings.TrimSpace(item), ":")
		if len(parts) < 3 {
			continue
		}
		if parts[len(parts)-1] == "admin" {
			return parts[0], strings.Join(parts[1:len(parts)-1], ":"), true
		}
	}
	return "", "", false
}

// doJSON stuurt een verzoek en geeft status en body. Zonder Authorization als token leeg is.
func doJSON(ctx context.Context, d Deps, token, method, path string, in any) (int, []byte, error) {
	var rd io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return 0, nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, d.BaseURL+path, rd)
	if err != nil {
		return 0, nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := d.Client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}

// Login doet POST /api/v1/auth/login en geeft de Session met token.
func Login(ctx context.Context, d Deps, user, password string) (Session, error) {
	code, body, err := doJSON(ctx, d, "", http.MethodPost, "/api/v1/auth/login",
		map[string]string{"username": user, "password": password})
	if err != nil {
		return Session{}, redact(err, password)
	}
	if code != http.StatusOK {
		return Session{}, redact(fmt.Errorf("inloggen mislukt: status %d: %s", code, strings.TrimSpace(string(body))), password)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Token == "" {
		return Session{}, errors.New("inloggen mislukt: geen token in antwoord")
	}
	return Session{Deps: d, Token: out.Token}, nil
}

// ExtractFingerprint haalt de eerste SHA-256-vingerafdruk uit een tekst, anders "".
func ExtractFingerprint(text string) string {
	return fingerprintRe.FindString(text)
}

// call is een verzoek met sessietoken; status >= 300 wordt een fout met statuscode en servertekst.
func (s Session) call(ctx context.Context, method, path string, in any) ([]byte, error) {
	code, body, err := doJSON(ctx, s.Deps, s.Token, method, path, in)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return body, fmt.Errorf("status %d: %s", code, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func redact(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	for _, sec := range secrets {
		if sec != "" {
			msg = strings.ReplaceAll(msg, sec, "***")
		}
	}
	return errors.New(msg)
}

// TokenSetup maakt het EIGEN acceptatietoken (fosyx@pve!acceptatie, zonder replace) en vertrouwt zo nodig het certificaat.
// Het token 'core' wordt nooit gebruikt: een ander token-id in het antwoord is een fout.
func (s Session) TokenSetup(ctx context.Context, cfg testenv.Config) (tp TokenPair, trusted bool, err error) {
	req := map[string]any{
		"host_url": cfg.URL, "admin_user": cfg.Admin, "admin_password": cfg.Password,
		"user": AcceptUser, "token_name": AcceptTokenNam,
	}
	body, err := s.call(ctx, http.MethodPost, "/api/v1/hosts/token-setup", req)
	if err != nil {
		fp := ExtractFingerprint(string(body))
		if fp == "" {
			return tp, false, redact(err, cfg.Password)
		}
		req["trust_fingerprint"] = fp
		trusted = true
		body, err = s.call(ctx, http.MethodPost, "/api/v1/hosts/token-setup", req)
		if err != nil {
			return tp, false, redact(err, cfg.Password)
		}
	}
	var out struct {
		TokenID     string `json:"token_id"`
		TokenSecret string `json:"token_secret"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.TokenID == "" || out.TokenSecret == "" {
		return tp, false, errors.New("antwoord bevat geen token")
	}
	if out.TokenID != AcceptTokenID {
		return TokenPair{Secret: out.TokenSecret}, trusted, fmt.Errorf("onverwacht token-id %q (verwacht %s)", out.TokenID, AcceptTokenID)
	}
	return TokenPair{ID: out.TokenID, Secret: out.TokenSecret}, trusted, nil
}

func hostInput(cfg testenv.Config, tp TokenPair, node string, trusted bool) map[string]any {
	in := map[string]any{
		"naam": HostName, "adres": cfg.URL, "token_id": tp.ID, "token_secret": tp.Secret,
	}
	if node != "" {
		in["node"] = node
	}
	if trusted {
		in["zelfondertekend_accepteren"] = true
	}
	return in
}

// Check test de verbinding en geeft de nodenaam.
func (s Session) Check(ctx context.Context, cfg testenv.Config, tp TokenPair, trusted bool) (node string, err error) {
	body, err := s.call(ctx, http.MethodPost, "/api/v1/hosts/check", hostInput(cfg, tp, "", trusted))
	if err != nil {
		return "", redact(err, tp.Secret, cfg.Password)
	}
	var out struct {
		Node string `json:"node"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("onleesbaar antwoord: %v", err)
	}
	return out.Node, nil
}

type hostRow struct {
	ID   int64  `json:"id"`
	Naam string `json:"naam"`
}

func (s Session) listHosts(ctx context.Context) ([]hostRow, error) {
	body, err := s.call(ctx, http.MethodGet, "/api/v1/hosts", nil)
	if err != nil {
		return nil, err
	}
	var rows []hostRow
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("onleesbare hostlijst: %v", err)
	}
	return rows, nil
}

// Save koppelt de host HostName met het eigen token (status 201). Een restant is al eerder verwijderd.
func (s Session) Save(ctx context.Context, cfg testenv.Config, tp TokenPair, node string, trusted bool) (id int64, err error) {
	code, body, err := doJSON(ctx, s.Deps, s.Token, http.MethodPost, "/api/v1/hosts", hostInput(cfg, tp, node, trusted))
	if err != nil {
		return 0, redact(err, tp.Secret, cfg.Password)
	}
	if code != http.StatusCreated {
		return 0, redact(fmt.Errorf("status %d: %s", code, strings.TrimSpace(string(body))), tp.Secret, cfg.Password)
	}
	var h hostRow
	if err := json.Unmarshal(body, &h); err != nil {
		return 0, fmt.Errorf("onleesbaar antwoord: %v", err)
	}
	return h.ID, nil
}

func report(out io.Writer, step string, err error) bool {
	if err != nil {
		fmt.Fprintf(out, "FOUT %s: %v\n", step, err)
		return false
	}
	fmt.Fprintf(out, "OK  %s\n", step)
	return true
}
