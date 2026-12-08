package dbsizing

import (
	"context"
	"fosyx-platform/features/ybcatalog"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// ListSupportedVersions — GET /api/v1/databases/sizing/versions.
// Hersteld: geeft ybcatalog.Versions() terug (zoals spec en test eisen), niet SupportedVersions().
func ListSupportedVersions(ctx context.Context, env Env, who platform.Principal, req ListSupportedVersionsRequest) ([]string, error) {
	return ybcatalog.Versions(), nil
}

// GetHostCapacity — GET /api/v1/databases/sizing/host.
// Geeft de capaciteit van Core-host req.Host (0 = eerste host), of nil (200 met null) als er geen host is geregistreerd: geef LoadHostIfConfigured(ctx, req.Host) (host.go) ongewijzigd terug; fouten (ErrNotFound bij onbekende host, ErrHostUnavailable bij onbereikbaar) ook ongewijzigd. Geen ErrNotConfigured.
// Fouten: ErrNotFound, ErrHostUnavailable.
func GetHostCapacity(ctx context.Context, env Env, who platform.Principal, req GetHostCapacityRequest) (*HostCapacity, error) {
	return LoadHostIfConfigured(ctx, req.Host)
}

// ProposeSizing — POST /api/v1/databases/sizing/proposal.
// Geeft een dimensioneringsvoorstel zonder iets te installeren; zie spec.yaml voor de stappen.
// Fouten: ErrInvalidNodes, ErrInvalidSizing, ErrInsufficientCapacity, ErrNotConfigured, ErrNotFound, ErrHostUnavailable.
func ProposeSizing(ctx context.Context, env Env, who platform.Principal, req ProposeSizingRequest) (Proposal, error) {
	body := req.Body

	rf, err := ValidateNodes(body.Nodes)
	if err != nil {
		return Proposal{}, err
	}
	pol, err := MergePolicy(body.Policy)
	if err != nil {
		return Proposal{}, err
	}
	netw, err := ValidateNetwork(body.Network, body.Nodes)
	if err != nil {
		return Proposal{}, err
	}
	host, err := LoadHost(ctx, body.Host)
	if err != nil {
		return Proposal{}, err
	}
	st, err := ChooseStorage(host.Storages, body.Storage)
	if err != nil {
		return Proposal{}, err
	}
	pool := PoolOf(host, st, pol)

	var mode string
	var per NodeSpec
	switch body.Mode {
	case "", ModeAuto:
		mode = ModeAuto
		per, err = AutoSize(pool, body.Nodes, pol)
		if err != nil {
			return Proposal{}, err
		}
	case ModeManual:
		if body.Resources == nil {
			return Proposal{}, &SizingError{Base: ErrInvalidSizing, Msg: "resources are required for manual mode"}
		}
		if err := CheckManual(*body.Resources, body.Nodes, pool); err != nil {
			return Proposal{}, err
		}
		if err := CheckManualMin(*body.Resources, pol.Min); err != nil {
			return Proposal{}, err
		}
		mode = ModeManual
		per = *body.Resources
	default:
		return Proposal{}, &SizingError{Base: ErrInvalidSizing, Msg: "mode must be auto or manual"}
	}

	return Proposal{
		Nodes:             body.Nodes,
		ReplicationFactor: rf,
		Mode:              mode,
		PerNode:           per,
		Storage:           st.Name,
		Network:           netw,
		Warnings:          []string{SingleHostWarning},
		Host:              host,
	}, nil
}
