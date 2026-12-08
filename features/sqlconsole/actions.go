package sqlconsole

import (
	"context"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/platform"
	"strings"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// OpenSession — POST /api/v1/databases/sqlconsole/sessions.
// Opent een console-sessie met eigen verbindingspool, alleen admin.
func OpenSession(ctx context.Context, env Env, who platform.Principal, req OpenSessionRequest) (SessionView, error) {
	in := req.Body
	rt, err := needRuntime(ctx)
	if err != nil {
		return SessionView{}, err
	}
	c, err := rt.Clusters.GetCluster(ctx, in.ClusterID)
	if err != nil {
		return SessionView{}, asNotFound(err)
	}
	if c.TenantID != who.TenantID {
		return SessionView{}, ErrNotFound
	}
	if c.Status != dbclusters.StatusRunning && c.Status != dbclusters.StatusDegraded {
		return SessionView{}, ErrClusterNotReady
	}
	db := strings.TrimSpace(in.Database)
	user := strings.TrimSpace(in.User)
	if db == "" {
		db = c.Database
	}
	if user == "" {
		user = c.DBUser
	}
	if err := CheckConsoleTarget(db, user, c.DBUser); err != nil {
		return SessionView{}, err
	}
	ex, secret, err := connectExecutor(ctx, rt, c, db, user)
	if err != nil {
		return SessionView{}, err
	}
	info := SessionInfo{
		ID:        rt.NewID(),
		UserID:    who.ID,
		Username:  who.Username,
		TenantID:  who.TenantID,
		ClusterID: c.ID,
		Database:  db,
		DBUser:    user,
		Secret:    secret,
		CreatedAt: env.Now(),
	}
	rt.Sessions.Add(info, ex, env.Now())
	writeAudit(ctx, rt, who, BuildAuditInput(ActionOpen, info, "", QueryResult{Status: StatusOK}))
	return SessionView{
		ID:        info.ID,
		ClusterID: c.ID,
		Database:  db,
		User:      user,
		ExpiresAt: env.Now().Add(rt.Idle),
	}, nil
}

// RunQuery — POST /api/v1/databases/sqlconsole/sessions/{id}/query.
// Voert SQL uit in sessie {id}, alleen admin. in := req.Body. Stappen: (1) rt, err := needRuntime(ctx). (2) ValidateSQL(in.SQL):
// fout ongewijzigd teruggeven (400). (3) info, ex, ok := rt.Sessions.Touch(req.ID, who, env.Now()); !ok: ErrNotFound (ook voor
// een sessie van een andere gebruiker of tenant). (4) limit := NormalizeLimit(in.Limit); to := NormalizeTimeout(in.TimeoutSeconds).
// (5) cctx, cancel := context.WithTimeout(ctx, to); defer cancel(); start := time.Now() (echte klok, voor de duur);
// raw, err := ex.Query(cctx, in.SQL, limit+1); elapsed := time.Since(start). Bij err: res = ErrorResult(err, to, info.Secret, elapsed),
// anders res = BuildResult(raw, limit, elapsed). (6) Daarna ALTIJD (ook bij fout of time-out): writeAudit(ctx, rt, who,
// BuildAuditInput(ActionQuery, info, in.SQL, res)) en h := NewHistoryEntry(info, in.SQL, res, env.Now());
// env.Store.CreateConsoleHistory(ctx, &h); een fout bij het bewaren van de geschiedenis wordt genegeerd. (7) return res, nil:
// een SQL-fout is GEEN actiefout (200 met res.Status == StatusError).
// Fouten: ErrNotFound, ErrInvalidSQL.
func RunQuery(ctx context.Context, env Env, who platform.Principal, req RunQueryRequest) (QueryResult, error) {
	in := req.Body
	rt, err := needRuntime(ctx)
	if err != nil {
		return QueryResult{}, err
	}
	if err := ValidateSQL(in.SQL); err != nil {
		return QueryResult{}, err
	}
	info, ex, ok := rt.Sessions.Touch(req.ID, who, env.Now())
	if !ok {
		return QueryResult{}, ErrNotFound
	}
	limit := NormalizeLimit(in.Limit)
	to := NormalizeTimeout(in.TimeoutSeconds)
	cctx, cancel := context.WithTimeout(ctx, to)
	defer cancel()
	start := env.Now()
	raw, err := ex.Query(cctx, in.SQL, limit+1)
	elapsed := env.Now().Sub(start)
	var res QueryResult
	if err != nil {
		res = ErrorResult(err, to, info.Secret, elapsed)
	} else {
		res = BuildResult(raw, limit, elapsed)
	}
	writeAudit(ctx, rt, who, BuildAuditInput(ActionQuery, info, in.SQL, res))
	h := NewHistoryEntry(info, in.SQL, res, env.Now())
	_ = env.Store.CreateConsoleHistory(ctx, &h)
	return res, nil
}

// CloseSession — DELETE /api/v1/databases/sqlconsole/sessions/{id}.
// Sluit sessie {id} en ruimt de pool op, alleen admin. rt, err := needRuntime(ctx). info, closed := rt.Sessions.Close(req.ID, who).
// Is closed: writeAudit(ctx, rt, who, BuildAuditInput(ActionClose, info, "", QueryResult{Status: StatusOK})). Onbekend, al gesloten of
// van een andere gebruiker is geen fout (antwoord 204, idempotent); een sessie van een ander wordt niet gesloten en niet geaudit.
func CloseSession(ctx context.Context, env Env, who platform.Principal, req CloseSessionRequest) error {
	rt, err := needRuntime(ctx)
	if err != nil {
		return err
	}
	info, closed := rt.Sessions.Close(req.ID, who)
	if closed {
		writeAudit(ctx, rt, who, BuildAuditInput(ActionClose, info, "", QueryResult{Status: StatusOK}))
	}
	return nil
}

// ListHistory — GET /api/v1/databases/sqlconsole/history.
// Geschiedenis van de ingelogde admin voor één cluster, nieuwste eerst. items, err := env.Store.ListHistoryByUserCluster(ctx,
// who.TenantID, who.ID, req.Cluster) (fout ongewijzigd teruggeven; items staan op ID oplopend). return PageHistory(items, req.After,
// req.Limit), nil. Items is nooit nil.
func ListHistory(ctx context.Context, env Env, who platform.Principal, req ListHistoryRequest) (HistoryPage, error) {
	items, err := env.Store.ListHistoryByUserCluster(ctx, who.TenantID, who.ID, req.Cluster)
	if err != nil {
		return HistoryPage{}, err
	}
	return PageHistory(items, req.After, req.Limit), nil
}
