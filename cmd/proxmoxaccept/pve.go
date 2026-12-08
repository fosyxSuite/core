package main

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

	"fosyx-platform/features/testenv"
)

// PVE is een rechtstreekse verbinding met de Proxmox-testserver (admin-ticket). Wordt alleen gebruikt om
// restanten met prefix dt-accept- en het eigen token op te ruimen; Core heeft daar geen API voor.
type PVE struct {
	Deps   Deps
	Base   string // cfg.URL zonder slash op het eind
	Ticket string
	CSRF   string
}

func (p PVE) client() *http.Client {
	if p.Deps.PVE != nil {
		return p.Deps.PVE
	}
	return p.Deps.Client
}

// PVELogin meldt aan bij Proxmox en geeft de PVE met ticket en CSRF-token.
func PVELogin(ctx context.Context, d Deps, cfg testenv.Config) (PVE, error) {
	p := PVE{Deps: d, Base: strings.TrimRight(cfg.URL, "/")}
	form := url.Values{"username": {cfg.Admin}, "password": {cfg.Password}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Base+"/api2/json/access/ticket", strings.NewReader(form.Encode()))
	if err != nil {
		return p, redact(err, cfg.Password)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := p.client().Do(req)
	if err != nil {
		return p, redact(fmt.Errorf("proxmox aanmelden mislukt: %v", err), cfg.Password)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return p, fmt.Errorf("proxmox aanmelden mislukt: status %d", resp.StatusCode)
	}
	var out struct {
		Data struct {
			Ticket string `json:"ticket"`
			CSRF   string `json:"CSRFPreventionToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Data.Ticket == "" {
		return p, errors.New("proxmox aanmelden mislukt: geen ticket in antwoord")
	}
	p.Ticket, p.CSRF = out.Data.Ticket, out.Data.CSRF
	return p, nil
}

// do stuurt een verzoek naar Proxmox met ticket-cookie en (niet bij GET) CSRF-header.
func (p PVE) do(ctx context.Context, method, path string, form map[string]string) (int, []byte, error) {
	var rd io.Reader
	if len(form) > 0 {
		v := url.Values{}
		for k, x := range form {
			v.Set(k, x)
		}
		rd = strings.NewReader(v.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, p.Base+"/api2/json"+path, rd)
	if err != nil {
		return 0, nil, err
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Cookie", "PVEAuthCookie="+p.Ticket)
	if method != http.MethodGet {
		req.Header.Set("CSRFPreventionToken", p.CSRF)
	}
	resp, err := p.client().Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("proxmox %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}

// data voert een verzoek uit, eist status 200 en geeft het ruwe data-veld.
func (p PVE) data(ctx context.Context, method, path string) (json.RawMessage, error) {
	code, body, err := p.do(ctx, method, path, nil)
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("proxmox %s %s: status %d", method, path, code)
	}
	var out struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("onleesbaar antwoord: %v", err)
	}
	return out.Data, nil
}

// Nodes geeft de namen van alle nodes.
func (p PVE) Nodes(ctx context.Context) ([]string, error) {
	raw, err := p.data(ctx, http.MethodGet, "/nodes")
	if err != nil {
		return nil, err
	}
	var list []struct {
		Node string `json:"node"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("onleesbare nodelijst: %v", err)
	}
	names := make([]string, 0, len(list))
	for _, n := range list {
		names = append(names, n.Node)
	}
	return names, nil
}

// Containers geeft de LXC-containers van een node.
func (p PVE) Containers(ctx context.Context, node string) ([]PVECT, error) {
	raw, err := p.data(ctx, http.MethodGet, "/nodes/"+url.PathEscape(node)+"/lxc")
	if err != nil {
		return nil, err
	}
	var list []struct {
		VMID   json.RawMessage `json:"vmid"`
		Name   string          `json:"name"`
		Status string          `json:"status"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("onleesbare containerlijst: %v", err)
	}
	out := make([]PVECT, 0, len(list))
	for _, c := range list {
		id, _ := strconv.Atoi(strings.Trim(string(c.VMID), `"`))
		out = append(out, PVECT{VMID: id, Name: c.Name, Status: c.Status})
	}
	return out, nil
}

// waitTask wacht tot een Proxmox-taak gestopt is (max 2 minuten); exitstatus anders dan OK is een fout.
func (p PVE) waitTask(ctx context.Context, node string, upid string) error {
	if upid == "" {
		return nil
	}
	wctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	poll := p.Deps.Poll
	if poll <= 0 {
		poll = 2 * time.Second
	}
	path := "/nodes/" + url.PathEscape(node) + "/tasks/" + url.PathEscape(upid) + "/status"
	for {
		raw, err := p.data(wctx, http.MethodGet, path)
		if err != nil {
			return err
		}
		var st struct {
			Status     string `json:"status"`
			Exitstatus string `json:"exitstatus"`
		}
		if json.Unmarshal(raw, &st) == nil && st.Status == "stopped" {
			if st.Exitstatus != "OK" {
				return fmt.Errorf("taak mislukt: %s", st.Exitstatus)
			}
			return nil
		}
		select {
		case <-wctx.Done():
			return fmt.Errorf("taak niet klaar: %v", wctx.Err())
		case <-time.After(poll):
		}
	}
}

// act voert een wijzigend verzoek uit en wacht op de taak (data = UPID).
func (p PVE) act(ctx context.Context, method, path, node string) error {
	code, body, err := p.do(ctx, method, path, nil)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("proxmox %s %s: status %d", method, path, code)
	}
	var out struct {
		Data string `json:"data"`
	}
	_ = json.Unmarshal(body, &out)
	return p.waitTask(ctx, node, out.Data)
}

// Destroy verwijdert één dt-accept--container; weigert alles anders zonder verzoek.
func (p PVE) Destroy(ctx context.Context, node string, ct PVECT) error {
	if !IsAcceptName(ct.Name) {
		return fmt.Errorf("weiger container %q te verwijderen", ct.Name)
	}
	base := fmt.Sprintf("/nodes/%s/lxc/%d", url.PathEscape(node), ct.VMID)
	if ct.Status == "running" {
		if err := p.act(ctx, http.MethodPost, base+"/status/stop", node); err != nil {
			return err
		}
	}
	return p.act(ctx, http.MethodDelete, base+"?purge=1", node)
}

// DeleteToken verwijdert alleen het eigen token fosyx@pve!acceptatie.
func (p PVE) DeleteToken(ctx context.Context) error {
	path := "/access/users/" + AcceptUser + "/token"
	code, body, err := p.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if code == http.StatusNotFound {
		return nil
	}
	if code != http.StatusOK {
		return fmt.Errorf("proxmox GET %s: status %d", path, code)
	}
	var out struct {
		Data []struct {
			TokenID string `json:"tokenid"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return fmt.Errorf("onleesbare tokenlijst: %v", err)
	}
	found := false
	for _, t := range out.Data {
		if t.TokenID == AcceptTokenNam {
			found = true
		}
	}
	if !found {
		return nil
	}
	code, _, err = p.do(ctx, http.MethodDelete, path+"/"+AcceptTokenNam, nil)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("proxmox token verwijderen: status %d", code)
	}
	return nil
}

// SweepContainers stopt en verwijdert op alle nodes alle containers met prefix dt-accept- (en niets anders).
func SweepContainers(ctx context.Context, p PVE) error {
	nodes, err := p.Nodes(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, n := range nodes {
		list, err := p.Containers(ctx, n)
		if err != nil {
			errs = append(errs, fmt.Errorf("node %s: %w", n, err))
			continue
		}
		for _, ct := range PickAcceptContainers(list) {
			if err := p.Destroy(ctx, n, ct); err != nil {
				errs = append(errs, fmt.Errorf("container %d: %w", ct.VMID, err))
			}
		}
	}
	return errors.Join(errs...)
}
