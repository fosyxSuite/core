package hosts

import (
	"context"
	"errors"
	"strings"
	"sync"

	"fosyx-platform/platform"
)

// Herstel: actions.go volgt nu de spec (meerdere hosts, nodes, label, overzicht, historie, in-gebruik-controle); de oude versie met ErrMaxOneHost en panic-stubs is vervangen.

// Herstel: andere fouten dan 403 gaan door MapProbeError, zodat DNS, certificaat, verbinding en proxmox-status behouden blijven.
// listNodesFor geeft de nodes van de host; een 403 geeft nil zonder fout, elke andere fout is MapProbeError(err).
func listNodesFor(ctx context.Context, rt Runtime, conn Conn) ([]string, error) {
	nodes, err := listNodes(ctx, rt.Adapter, conn)
	if err == nil {
		return nodes, nil
	}
	if errors.Is(err, ErrTokenForbidden) {
		return nil, nil
	}
	return nil, MapProbeError(err)
}

// Herstel: SkipTLSVerify volgt ZelfondertekendAccepteren, zodat een geaccepteerd certificaat de verbinding doorlaat.
// connFromInput bouwt de verbinding uit de invoer (zonder node).
func connFromInput(in HostInput) Conn {
	return Conn{
		Address:       NormalizeAddress(in.Adres),
		TokenID:       strings.TrimSpace(in.TokenID),
		TokenSecret:   in.TokenSecret,
		SkipTLSVerify: in.ZelfondertekendAccepteren,
	}
}

// Herstel: aanmaken mag door als de enige fout een nog lege naam is (die vult de node in).
func onlyEmptyName(in HostInput, fields map[string]string) bool {
	_, naam := fields["naam"]
	return strings.TrimSpace(in.Naam) == "" && len(fields) == 1 && naam
}

// pickNode haalt de nodes op en kiest de gewenste node; een onbekende node is een FieldError.
func pickNode(ctx context.Context, rt Runtime, conn Conn, wanted string) (string, []string, error) {
	nodes, err := listNodesFor(ctx, rt, conn)
	if err != nil {
		return "", nil, err
	}
	node, msg := ResolveNode(nodes, wanted)
	if msg != "" {
		return "", nil, FieldError{Fields: map[string]string{"node": msg}}
	}
	return node, nodes, nil
}

// CreateHost — POST /api/v1/hosts.
func CreateHost(ctx context.Context, env Env, who platform.Principal, req CreateHostRequest) (HostView, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return HostView{}, err
	}
	if len(rt.Key) == 0 {
		return HostView{}, ErrNoKey
	}
	existing, err := env.Store.ListHost(ctx, 1000, 0)
	if err != nil {
		return HostView{}, err
	}
	// Herstel: alleen een lege naam blokkeert niet; die wordt de node. Andere veldfouten blijven vóór de adapter.
	fields := ValidateNewHost(req.Body, existing)
	if len(fields) > 0 && !onlyEmptyName(req.Body, fields) {
		return HostView{}, FieldError{Fields: fields}
	}
	conn := connFromInput(req.Body)
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	node, _, err := pickNode(cctx, rt, conn, req.Body.Node)
	if err != nil {
		return HostView{}, err
	}
	name, msg := NameForStore(req.Body, node, existing)
	if msg != "" {
		return HostView{}, FieldError{Fields: map[string]string{"naam": msg}}
	}
	conn.Node = node
	// Herstel: 403 of een lege nodelijst is geen fout bij aanmaken; de host wordt met lege capaciteit opgeslagen.
	snap, _, err := probeDetail(cctx, rt.Adapter, conn)
	if err != nil {
		return HostView{}, err
	}
	nonce, err := NewNonce()
	if err != nil {
		return HostView{}, err
	}
	enc, err := EncryptSecret(rt.Key, conn.TokenSecret, nonce)
	if err != nil {
		return HostView{}, err
	}
	h := ApplyLive(Host{
		Name:           name,
		Label:          strings.TrimSpace(req.Body.Label),
		Node:           node,
		Address:        conn.Address,
		TokenID:        conn.TokenID,
		TokenSecretEnc: enc,
		SelfSigned:     conn.SkipTLSVerify,
		CreatedAt:      env.Now(),
	}, snap, env.Now())
	if err = env.Store.CreateHost(ctx, &h); err != nil {
		return HostView{}, err
	}
	return ToHostViewFull(h), nil
}

// ListHosts — GET /api/v1/hosts.
func ListHosts(ctx context.Context, env Env, who platform.Principal, req ListHostsRequest) ([]HostView, error) {
	hs, err := env.Store.ListHost(ctx, 100, 0)
	if err != nil {
		return nil, err
	}
	out := make([]HostView, 0, len(hs))
	for _, h := range hs {
		out = append(out, ToHostViewFull(h))
	}
	return out, nil
}

// GetHost — GET /api/v1/hosts/{id}.
func GetHost(ctx context.Context, env Env, who platform.Principal, req GetHostRequest) (HostDetail, error) {
	h, err := env.Store.GetHost(ctx, req.ID)
	if err != nil {
		return HostDetail{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return HostDetail{}, err
	}
	conn, err := connFor(rt, h)
	if err != nil {
		return HostDetail{}, err
	}
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	snap, err := rt.Adapter.Capacity(cctx, conn)
	switch {
	case err == nil:
		h = ApplyLive(h, snap, env.Now())
	case errors.Is(err, ErrTokenForbidden):
	default:
		h = MarkOffline(h)
	}
	if err = env.Store.UpdateHost(ctx, &h); err != nil {
		return HostDetail{}, err
	}
	d := ToDetail(h)
	d.HostView = ToHostViewFull(h)
	return d, nil
}

// DeleteHost — DELETE /api/v1/hosts/{id}.
func DeleteHost(ctx context.Context, env Env, who platform.Principal, req DeleteHostRequest) error {
	if _, err := env.Store.GetHost(ctx, req.ID); err != nil {
		return err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return err
	}
	if rt.InUse != nil {
		apps, err := rt.InUse(ctx, req.ID)
		if err != nil {
			return err
		}
		if len(apps) > 0 {
			return InUseError{Apps: apps}
		}
	}
	return env.Store.DeleteHost(ctx, req.ID)
}

// ListContainers — GET /api/v1/hosts/{id}/containers.
func ListContainers(ctx context.Context, env Env, who platform.Principal, req ListContainersRequest) ([]Container, error) {
	h, err := env.Store.GetHost(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return nil, err
	}
	conn, err := connFor(rt, h)
	if err != nil {
		return nil, err
	}
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	cs, err := rt.Adapter.Containers(cctx, conn)
	if err != nil {
		h = MarkOffline(h)
		if err = env.Store.UpdateHost(ctx, &h); err != nil {
			return nil, err
		}
		return nil, ErrHostUnreachable
	}
	return NormalizeContainers(cs), nil
}

// ListTemplates — GET /api/v1/hosts/{id}/templates.
func ListTemplates(ctx context.Context, env Env, who platform.Principal, req ListTemplatesRequest) ([]TemplateInfo, error) {
	h, err := env.Store.GetHost(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return nil, err
	}
	conn, err := connFor(rt, h)
	if err != nil {
		return nil, err
	}
	cctx, cancel := context.WithTimeout(ctx, TemplateTimeout)
	defer cancel()
	apps, err := rt.Adapter.Appliances(cctx, conn)
	if err != nil {
		return nil, TemplateProxmoxError(err)
	}
	return FilterTemplates(CleanAppliances(apps), req.Q), nil
}

// DownloadTemplate — POST /api/v1/hosts/{id}/templates/download.
func DownloadTemplate(ctx context.Context, env Env, who platform.Principal, req DownloadTemplateRequest) (TemplateDownloadResult, error) {
	fields := ValidateDownloadInput(req.Body)
	if len(fields) > 0 {
		return TemplateDownloadResult{}, FieldError{Fields: fields}
	}
	h, err := env.Store.GetHost(ctx, req.ID)
	if err != nil {
		return TemplateDownloadResult{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return TemplateDownloadResult{}, err
	}
	conn, err := connFor(rt, h)
	if err != nil {
		return TemplateDownloadResult{}, err
	}
	cctx, cancel := context.WithTimeout(ctx, TemplateTimeout)
	defer cancel()
	apps, err := rt.Adapter.Appliances(cctx, conn)
	if err != nil {
		return TemplateDownloadResult{}, TemplateProxmoxError(err)
	}
	storages, err := rt.Adapter.TemplateStorages(cctx, conn)
	if err != nil {
		return TemplateDownloadResult{}, TemplateProxmoxError(err)
	}
	fields = CheckDownloadTarget(req.Body, CleanAppliances(apps), storages)
	if len(fields) > 0 {
		return TemplateDownloadResult{}, FieldError{Fields: fields}
	}
	tpl := strings.TrimSpace(req.Body.Template)
	st := strings.TrimSpace(req.Body.Storage)
	vols, err := rt.Adapter.StorageTemplates(cctx, conn, st)
	if err != nil {
		return TemplateDownloadResult{}, TemplateProxmoxError(err)
	}
	if TemplatePresent(vols, st, tpl) {
		return TemplateDownloadResult{Status: TemplateAlreadyPresent, Template: tpl, Storage: st}, nil
	}
	upid, err := rt.Adapter.DownloadTemplate(cctx, conn, st, tpl)
	if err != nil {
		return TemplateDownloadResult{}, TemplateProxmoxError(err)
	}
	return TemplateDownloadResult{Status: TemplateStarted, TaskID: upid, Template: tpl, Storage: st}, nil
}

// CheckHostConnection — POST /api/v1/hosts/check.
func CheckHostConnection(ctx context.Context, env Env, who platform.Principal, req CheckHostConnectionRequest) (HostCheckResult, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return HostCheckResult{}, err
	}
	// Herstel: de verbindingscheck eist geen naam; het formulier stuurt die pas bij het opslaan.
	fields := ValidateHostInput(req.Body)
	if strings.TrimSpace(req.Body.Naam) == "" {
		delete(fields, "naam")
	}
	if len(fields) > 0 {
		return HostCheckResult{}, FieldError{Fields: fields}
	}
	conn := connFromInput(req.Body)
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	node, nodes, err := pickNode(cctx, rt, conn, req.Body.Node)
	if err != nil {
		return HostCheckResult{}, err
	}
	conn.Node = node
	// Herstel: een 403 of lege nodelijst bij de testknop is token_geen_rechten, geen geslaagde verbinding.
	_, forbidden, err := probeDetail(cctx, rt.Adapter, conn)
	if err != nil {
		return HostCheckResult{}, err
	}
	if forbidden {
		return HostCheckResult{}, ErrTokenNoRights
	}
	if nodes == nil {
		nodes = []string{}
	}
	return HostCheckResult{Status: "ok", Node: node, Nodes: nodes}, nil
}

// refreshHost ververst één host; changed meldt of hij opgeslagen moet worden.
// Herstel: bij een verbindingsfout wordt eerst het alternatieve poortadres van een oude rij geprobeerd (healLegacyAddress), vóór MarkOffline.
func refreshHost(ctx context.Context, env Env, rt Runtime, h Host) (Host, bool) {
	conn, err := connFor(rt, h)
	if err != nil {
		return MarkOffline(h), true
	}
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	snap, err := rt.Adapter.Capacity(cctx, conn)
	switch {
	case err == nil:
		return ApplyLive(h, snap, env.Now()), true
	case errors.Is(err, ErrTokenForbidden):
		return h, false
	}
	if healed, ok := healLegacyAddress(ctx, env, rt, h, err); ok {
		return healed, true
	}
	return MarkOffline(h), true
}

// GetHostOverview — GET /api/v1/hosts/overview.
func GetHostOverview(ctx context.Context, env Env, who platform.Principal, req GetHostOverviewRequest) (HostOverview, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return HostOverview{}, err
	}
	hs, err := env.Store.ListHost(ctx, 100, 0)
	if err != nil {
		return HostOverview{}, err
	}
	changed := make([]bool, len(hs))
	var wg sync.WaitGroup
	for i := range hs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			hs[i], changed[i] = refreshHost(ctx, env, rt, hs[i])
		}(i)
	}
	wg.Wait()
	views := make([]HostView, 0, len(hs))
	for i := range hs {
		if changed[i] {
			if err = env.Store.UpdateHost(ctx, &hs[i]); err != nil {
				return HostOverview{}, err
			}
		}
		views = append(views, ToHostViewFull(hs[i]))
	}
	return BuildOverview(views), nil
}

// GetHostHistory — GET /api/v1/hosts/{id}/history.
func GetHostHistory(ctx context.Context, env Env, who platform.Principal, req GetHostHistoryRequest) (HostHistory, error) {
	h, err := env.Store.GetHost(ctx, req.ID)
	if err != nil {
		return HostHistory{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return HostHistory{}, err
	}
	conn, err := connFor(rt, h)
	if err != nil {
		return HostHistory{}, err
	}
	ha, ok := rt.Adapter.(HistoryAdapter)
	if !ok {
		return HostHistory{Status: h.Status, Punten: []HistoryPoint{}}, nil
	}
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	pts, err := ha.History(cctx, conn)
	if err != nil {
		if errors.Is(err, ErrTokenForbidden) {
			return HostHistory{Status: h.Status, Punten: []HistoryPoint{}}, nil
		}
		h = MarkOffline(h)
		if err = env.Store.UpdateHost(ctx, &h); err != nil {
			return HostHistory{}, err
		}
		return HostHistory{Status: StatusOffline, Punten: []HistoryPoint{}}, nil
	}
	if pts == nil {
		pts = []HistoryPoint{}
	}
	return HostHistory{Status: StatusOnline, Punten: pts}, nil
}
