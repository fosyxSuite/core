package hosts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// firstNode geeft de node voor de aanroep (c.Node of de eerste node) via nodeFor.
func (p *ProxmoxAPI) firstNode(ctx context.Context, c Conn) (string, error) {
	return p.nodeFor(ctx, c)
}

// post doet POST met form als application/x-www-form-urlencoded en leest het veld "data" in out.
func (p *ProxmoxAPI) post(ctx context.Context, c Conn, path string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Address+"/api2/json"+path, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("%w", ErrHostUnreachable)
	}
	req.Header.Set("Authorization", authHeader(c))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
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

// Appliances: GET /nodes/{node}/aplinfo.
func (p *ProxmoxAPI) Appliances(ctx context.Context, c Conn) ([]Appliance, error) {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return nil, err
	}
	out := []Appliance{}
	if err := p.get(ctx, c, "/nodes/"+url.PathEscape(node)+"/aplinfo", &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []Appliance{}
	}
	return out, nil
}

// TemplateStorages: GET /nodes/{node}/storage?content=vztmpl.
func (p *ProxmoxAPI) TemplateStorages(ctx context.Context, c Conn) ([]string, error) {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return nil, err
	}
	var rows []StorageRow
	if err := p.get(ctx, c, "/nodes/"+url.PathEscape(node)+"/storage?content=vztmpl", &rows); err != nil {
		return nil, err
	}
	return TemplateStorageNames(rows), nil
}

// StorageTemplates: GET /nodes/{node}/storage/{storage}/content?content=vztmpl.
func (p *ProxmoxAPI) StorageTemplates(ctx context.Context, c Conn, storage string) ([]string, error) {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return nil, err
	}
	var rows []ContentRow
	if err := p.get(ctx, c, "/nodes/"+url.PathEscape(node)+"/storage/"+url.PathEscape(storage)+"/content?content=vztmpl", &rows); err != nil {
		return nil, err
	}
	return TemplateVolIDs(rows), nil
}

// DownloadTemplate: POST /nodes/{node}/aplinfo; geeft de UPID zonder op de taak te wachten.
func (p *ProxmoxAPI) DownloadTemplate(ctx context.Context, c Conn, storage, template string) (string, error) {
	node, err := p.firstNode(ctx, c)
	if err != nil {
		return "", err
	}
	form := url.Values{}
	form.Set("storage", storage)
	form.Set("template", template)
	var upid string
	if err := p.post(ctx, c, "/nodes/"+url.PathEscape(node)+"/aplinfo", form, &upid); err != nil {
		return "", err
	}
	if upid == "" {
		return "", fmt.Errorf("proxmox: geen taak-id")
	}
	return upid, nil
}
