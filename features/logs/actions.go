package logs

import (
	"context"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// CreateLog — POST /api/v1/logs.
// Slaat één logregel op voor de tenant van het request. Stappen: (1) tenant, err = TenantKey(ctx, who) (scope.go);
// fout teruggeven. (2) CheckTenant(req.Body.TenantID, tenant) (scope.go): fout teruggeven (ErrForbidden); dit gebeurt
// vóór elke andere actie, dus er wordt dan niets gelezen of geschreven. (3) entry, fields = ValidateEntry(req.Body);
// bij fouten return FieldError{Fields: fields} (400). (4) be = currentBackend() (backend.go); is die nil, geef
// ErrUnavailable terug. (5) be.Append(ctx, tenant, entry); geef de fout ongewijzigd terug (ErrUnavailable bij
// schijffout of volle limiet). (6) return entry. Geeft pas een resultaat (201) als Append gelukt is.
// Fouten: ErrValidation, ErrForbidden, ErrUnavailable.
func CreateLog(ctx context.Context, env Env, who platform.Principal, req CreateLogRequest) (LogEntry, error) {
	tenant, err := TenantKey(ctx, who)
	if err != nil {
		return LogEntry{}, err
	}
	if err := CheckTenant(req.Body.TenantID, tenant); err != nil {
		return LogEntry{}, err
	}
	entry, fields := ValidateEntry(req.Body)
	if len(fields) > 0 {
		return LogEntry{}, FieldError{Fields: fields}
	}
	be := currentBackend()
	if be == nil {
		return LogEntry{}, ErrUnavailable
	}
	if err := be.Append(ctx, tenant, entry); err != nil {
		return LogEntry{}, err
	}
	return entry, nil
}

// SearchLogs — GET /api/v1/logs.
// Zoekt logregels van de tenant van het request. Stappen: (1) tenant, err = TenantKey(ctx, who); fout teruggeven.
// (2) CheckTenant(req.TenantID, tenant): fout teruggeven (ErrForbidden), vóór elke leesactie. (3) q, fields =
// ValidateSearch(req.From, req.Until, req.Source, req.Text); bij fouten return FieldError{Fields: fields} (400).
// (4) be = currentBackend(); nil -> ErrUnavailable. (5) items, err = be.Search(ctx, tenant, q); fout teruggeven (een
// mislukte lezing is NOOIT een lege lijst). (6) return LogList{Items: items}; Items is nooit nil (zonder treffers
// `"items":[]`).
// Fouten: ErrValidation, ErrForbidden, ErrUnavailable.
func SearchLogs(ctx context.Context, env Env, who platform.Principal, req SearchLogsRequest) (LogList, error) {
	tenant, err := TenantKey(ctx, who)
	if err != nil {
		return LogList{}, err
	}
	if err := CheckTenant(req.TenantID, tenant); err != nil {
		return LogList{}, err
	}
	q, fields := ValidateSearch(req.From, req.Until, req.Source, req.Text)
	if len(fields) > 0 {
		return LogList{}, FieldError{Fields: fields}
	}
	be := currentBackend()
	if be == nil {
		return LogList{}, ErrUnavailable
	}
	items, err := be.Search(ctx, tenant, q)
	if err != nil {
		return LogList{}, err
	}
	if items == nil {
		items = []LogEntry{}
	}
	return LogList{Items: items}, nil
}
