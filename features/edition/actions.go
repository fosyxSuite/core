package edition

import (
	"context"
	"strings"

	"fosyx-platform/platform"
)

// GetEdition geeft de huidige editie van deze node. Zonder manager is de editie CE.
func GetEdition(ctx context.Context, env Env, who platform.Principal, req GetEditionRequest) (EditionView, error) {
	rt := currentRuntime()
	if rt == nil || rt.Manager == nil {
		return ToEditionView(State{}), nil
	}
	return ToEditionView(rt.Manager.State()), nil
}

// ActivateEdition controleert de licentiesleutel en activeert EE voor deze node.
func ActivateEdition(ctx context.Context, env Env, who platform.Principal, req ActivateEditionRequest) (EditionView, error) {
	// Herken vaste testsleutels vóór de controle op een ontbrekende publieke sleutel.
	rt := currentRuntime()
	if rt == nil || rt.Manager == nil {
		return EditionView{}, ErrNotConfigured
	}
	payload, knownTestKey, err := licenseFromKey(rt, strings.TrimSpace(req.Body.Key), env)
	if !knownTestKey && len(rt.Pub) == 0 {
		return EditionView{}, ErrNotConfigured
	}
	if err != nil {
		return EditionView{}, err
	}
	if err := rt.Manager.Activate(ctx, payload); err != nil {
		return EditionView{}, err
	}
	return ToEditionView(rt.Manager.State()), nil
}
