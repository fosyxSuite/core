package monitoring

import (
	"context"
	"errors"
	"sort"
)

// MeasureHost meet één host. Maak cctx met context.WithTimeout(ctx, HostTimeout); cs, err :=
// rt.Source.Containers(cctx, ref.ID). Bij een fout: HostMonitor{ID, Naam, Status: HostUnreachable, Applicaties: []AppStatus{}}.
// Anders Status HostOnline en per container (volgorde van de bron, daarna gesorteerd op Naam): m, ok :=
// FindModule(mods, c.Name); is de module gevonden EN ContainerState(c.Status) == ContainerRunning, dan health :=
// rt.Prober.Health(cctx, m), anders health "". Gebruik BuildAppStatus(c, &m of nil, health). Applicaties is nooit nil.
func MeasureHost(ctx context.Context, rt Runtime, ref HostRef, mods []ModuleRef) HostMonitor {
	cctx, cancel := context.WithTimeout(ctx, HostTimeout)
	defer cancel()

	cs, err := rt.Source.Containers(cctx, ref.ID)
	if err != nil {
		return HostMonitor{
			ID:          ref.ID,
			Naam:        ref.Naam,
			Status:      HostUnreachable,
			Applicaties: []AppStatus{},
		}
	}

	apps := make([]AppStatus, 0, len(cs))
	for _, c := range cs {
		m, ok := FindModule(mods, c.Name)
		health := ""
		var mp *ModuleRef
		if ok {
			mp = &m
			if ContainerState(c.Status) == ContainerRunning {
				health = rt.Prober.Health(cctx, m)
			}
		}
		apps = append(apps, BuildAppStatus(c, mp, health))
	}

	sort.SliceStable(apps, func(i, j int) bool {
		return apps[i].Naam < apps[j].Naam
	})

	return HostMonitor{
		ID:          ref.ID,
		Naam:        ref.Naam,
		Status:      HostOnline,
		Applicaties: apps,
	}
}

// RecordTransitions vergelijkt elke app met de laatst opgeslagen AppState (env.Store.GetAppStateByHostApp(ctx, ref.ID,
// app.Naam); ErrNotFound = geen vorige meting) en handelt af met Transition(hadPrev, prev.Healthy, app.NietGezond).
// Bij "" : bestaat de state nog niet, maak hem dan aan (CreateAppState, Healthy = !NietGezond, UpdatedAt env.Now()),
// anders niets. Bij een actie: bouw StatusChange (Old/New = HealthHealthy of HealthUnhealthy, At = env.Now(), Versie
// app.Versie), id via newEventID(), topic en payload via BuildChangeMessage, publiceer met rt.Emit.Emit(ctx, tenant,
// topic, payload); ALLEEN als dat lukt de state opslaan (Create of Update, Healthy = !NietGezond). Mislukt publiceren
// of opslaan voor één app, onthoud dan de eerste fout en ga door met de volgende app. Geef aan het eind de eerste fout of nil.
func RecordTransitions(ctx context.Context, env Env, rt Runtime, tenant string, ref HostRef, apps []AppStatus) error {
	var first error
	remember := func(err error) {
		if first == nil && err != nil {
			first = err
		}
	}

	for _, app := range apps {
		prev, err := env.Store.GetAppStateByHostApp(ctx, ref.ID, app.Naam)
		hadPrev := true
		if errors.Is(err, ErrNotFound) {
			hadPrev = false
		} else if err != nil {
			remember(err)
			continue
		}

		action := Transition(hadPrev, prev.Healthy, app.NietGezond)
		now := env.Now()

		if action == "" {
			if !hadPrev {
				v := &AppState{
					HostID:    ref.ID,
					App:       app.Naam,
					Healthy:   !app.NietGezond,
					UpdatedAt: now,
				}
				remember(env.Store.CreateAppState(ctx, v))
			}
			continue
		}

		ch := StatusChange{
			Tenant: tenant,
			Host:   ref,
			App:    app.Naam,
			Versie: app.Versie,
			Old:    HealthHealthy,
			New:    HealthUnhealthy,
			At:     now,
		}
		if action == ActionRecovered {
			ch.Old = HealthUnhealthy
			ch.New = HealthHealthy
		}

		id, err := newEventID()
		if err != nil {
			remember(err)
			continue
		}
		topic, payload, err := BuildChangeMessage(ch, id)
		if err != nil {
			remember(err)
			continue
		}
		if err := rt.Emit.Emit(ctx, tenant, topic, payload); err != nil {
			remember(err)
			continue
		}

		if hadPrev {
			prev.Healthy = !app.NietGezond
			prev.UpdatedAt = now
			remember(env.Store.UpdateAppState(ctx, &prev))
		} else {
			v := &AppState{
				HostID:    ref.ID,
				App:       app.Naam,
				Healthy:   !app.NietGezond,
				UpdatedAt: now,
			}
			remember(env.Store.CreateAppState(ctx, v))
		}
	}

	return first
}
