package registration

import (
	"context"

	"fosyx-platform/features/gateway"
	"fosyx-platform/platform"
)

// registerSteps bouwt de vijf stappen in deze volgorde en met deze namen: StepGateway, StepIdentity, StepBus,
// StepMonitoring, StepAudit.
//   - gateway: created, err := r.Gateway.Ensure(ctx, gateway.App{Name, Upstream, Version}); undo = r.Gateway.Remove(ctx, m.Name) alleen als created.
//   - identity: r.Identity.EnsureClient(ctx, ClientFor(m)); undo = RemoveClient(ctx, m.Name) alleen als created.
//   - bus: topics via TopicsFor(m.Name, tenants) (fout teruggeven); made, err := r.Bus.EnsureTopics; undo = RemoveTopics(ctx, made) alleen als len(made) > 0.
//   - monitoring: r.Monitor.EnsureTarget(ctx, TargetFor(m)); undo = RemoveTarget(ctx, m.Name) alleen als created.
//   - audit: als r.Audit != nil: r.Audit.Log(ctx, ActionRegister, AuditEntity, m.Name); geen undo.
//
// De topicsfout van de bus-stap komt uit Do (niet uit registerSteps).
func (r *Registrar) registerSteps(m Module, tenants []string) []Step {
	return []Step{
		{
			Name: StepGateway,
			Do: func(ctx context.Context) (func(context.Context) error, error) {
				created, err := r.Gateway.Ensure(ctx, gateway.App{
					Name:     m.Name,
					Upstream: m.Upstream,
					Version:  m.Version,
				})
				if err != nil {
					return nil, err
				}
				if !created {
					return nil, nil
				}
				return func(ctx context.Context) error {
					return r.Gateway.Remove(ctx, m.Name)
				}, nil
			},
		},
		{
			Name: StepIdentity,
			Do: func(ctx context.Context) (func(context.Context) error, error) {
				created, err := r.Identity.EnsureClient(ctx, ClientFor(m))
				if err != nil {
					return nil, err
				}
				if !created {
					return nil, nil
				}
				return func(ctx context.Context) error {
					return r.Identity.RemoveClient(ctx, m.Name)
				}, nil
			},
		},
		{
			Name: StepBus,
			Do: func(ctx context.Context) (func(context.Context) error, error) {
				topics, err := TopicsFor(m.Name, tenants)
				if err != nil {
					return nil, err
				}
				made, err := r.Bus.EnsureTopics(ctx, topics)
				if err != nil {
					return nil, err
				}
				if len(made) == 0 {
					return nil, nil
				}
				return func(ctx context.Context) error {
					return r.Bus.RemoveTopics(ctx, made)
				}, nil
			},
		},
		{
			Name: StepMonitoring,
			Do: func(ctx context.Context) (func(context.Context) error, error) {
				created, err := r.Monitor.EnsureTarget(ctx, TargetFor(m))
				if err != nil {
					return nil, err
				}
				if !created {
					return nil, nil
				}
				return func(ctx context.Context) error {
					return r.Monitor.RemoveTarget(ctx, m.Name)
				}, nil
			},
		},
		{
			Name: StepAudit,
			Do: func(ctx context.Context) (func(context.Context) error, error) {
				if r.Audit != nil {
					if err := r.Audit.Log(ctx, ActionRegister, AuditEntity, m.Name); err != nil {
						return nil, err
					}
				}
				return nil, nil
			},
		},
	}
}

// cleanupSteps bouwt de opruimstappen: StepGateway (Gateway.Remove(m.Name)), StepIdentity (RemoveClient(m.Name)),
// StepBus (RemoveTopics(TopicsFor(m.Name, tenants)); fout van TopicsFor teruggeven), StepMonitoring (RemoveTarget(m.Name)),
// StepAudit (als r.Audit != nil: Log(ctx, ActionDeregister, AuditEntity, m.Name)).
// Hersteld: stub vervangen door echte implementatie.
func (r *Registrar) cleanupSteps(m Module, tenants []string) []CleanupStep {
	return []CleanupStep{
		{Name: StepGateway, Do: func(ctx context.Context) error {
			return r.Gateway.Remove(ctx, m.Name)
		}},
		{Name: StepIdentity, Do: func(ctx context.Context) error {
			return r.Identity.RemoveClient(ctx, m.Name)
		}},
		{Name: StepBus, Do: func(ctx context.Context) error {
			topics, err := TopicsFor(m.Name, tenants)
			if err != nil {
				return err
			}
			return r.Bus.RemoveTopics(ctx, topics)
		}},
		{Name: StepMonitoring, Do: func(ctx context.Context) error {
			return r.Monitor.RemoveTarget(ctx, m.Name)
		}},
		{Name: StepAudit, Do: func(ctx context.Context) error {
			if r.Audit == nil {
				return nil
			}
			return r.Audit.Log(ctx, ActionDeregister, AuditEntity, m.Name)
		}},
	}
}

// tenantsFor geeft r.Tenants(ctx), of nil als r.Tenants nil is.
func (r *Registrar) tenantsFor(ctx context.Context) ([]string, error) {
	if r.Tenants == nil {
		return nil, nil
	}
	return r.Tenants(ctx)
}

// Register registreert m bij gateway, identiteit, bus en monitoring en logt module.register.
// Stappen: (1) RequireAdmin(who); fout teruggeven (er gebeurt niets). (2) ctx = platform.WithPrincipal(ctx, who) zodat
// de audit-actor klopt. (3) tenants via tenantsFor (fout teruggeven als &StepFailure{Step: StepBus, ...}).
// (4) return RunSteps(ctx, r.registerSteps(m, tenants)). Idempotent: bestaande onderdelen worden niet dubbel gemaakt.
func (r *Registrar) Register(ctx context.Context, who platform.Principal, m Module) error {
	if err := RequireAdmin(who); err != nil {
		return err
	}
	ctx = platform.WithPrincipal(ctx, who)
	tenants, err := r.tenantsFor(ctx)
	if err != nil {
		return &StepFailure{Step: StepBus, Err: err}
	}
	return RunSteps(ctx, r.registerSteps(m, tenants))
}

// Deregister ruimt de registratie van m op en logt module.deregister.
// Stappen: (1) RequireAdmin(who). (2) ctx met WithPrincipal. (3) tenants via tenantsFor; fout teruggeven.
// (4) return RunCleanup(ctx, r.cleanupSteps(m, tenants)). Ontbrekende onderdelen geven geen fout.
func (r *Registrar) Deregister(ctx context.Context, who platform.Principal, m Module) error {
	if err := RequireAdmin(who); err != nil {
		return err
	}
	ctx = platform.WithPrincipal(ctx, who)
	tenants, err := r.tenantsFor(ctx)
	if err != nil {
		return err
	}
	return RunCleanup(ctx, r.cleanupSteps(m, tenants))
}
