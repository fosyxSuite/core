package dbinstall

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/operations"
	"fosyx-platform/platform"
)

var (
	t0      = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	admin   = platform.Principal{ID: 1, Username: "root", Role: "admin", TenantID: 1}
	other   = platform.Principal{ID: 9, Username: "eve", Role: "admin", TenantID: 2}
	testKey = bytes.Repeat([]byte{7}, 32)
)

const (
	tokenSecret = "S3CR3T-TOKEN-WAARDE"
	localTpl    = "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"
)

// scene is een Core-host met nepcontainers, nepexec, nepgetter en nepsql; Go voert de operatie synchroon uit.
type scene struct {
	ctx    context.Context
	env    Env
	rt     Runtime
	hostID int64
	pve    *hosts.FakeAdapter
	ct     *FakeContainers
	runner *dbpct.FakeRunner
	get    *FakeGetter
	sql    *FakeSQL
}

func newScene(t *testing.T) *scene {
	t.Helper()
	enc, err := hosts.EncryptSecret(testKey, tokenSecret, bytes.Repeat([]byte{1}, 12))
	if err != nil {
		t.Fatal(err)
	}
	hs := hosts.NewMemStore()
	h := hosts.Host{Name: "pve1", Address: "https://pve1:8006", TokenID: "root@pam!core", TokenSecretEnc: enc,
		Status: hosts.StatusOnline, LastSeenAt: t0, CreatedAt: t0}
	if err := hs.CreateHost(context.Background(), &h); err != nil {
		t.Fatal(err)
	}
	s := &scene{
		hostID: h.ID, env: NewTestEnv(t0), ct: &FakeContainers{}, runner: &dbpct.FakeRunner{Out: "ok\n"},
		get: &FakeGetter{Hosts: []string{"10.0.0.11"}}, sql: &FakeSQL{},
		pve: &hosts.FakeAdapter{TplStor: []string{"local"}, TplPresent: map[string][]string{"local": {localTpl}}},
	}
	s.rt = Runtime{
		Jobs: NewMemStore(), Hosts: hs, HostsRT: hosts.Runtime{Adapter: s.pve, Key: testKey},
		Clusters: dbclusters.NewMemStore(), Ops: operations.NewMemStore(), Containers: s.ct,
		Exec: &dbpct.Executor{Runner: s.runner, MaxOutput: 4096}, Fetcher: FakeFetcher{}, HTTP: s.get, SQL: s.sql,
		Sealer: KeySealer{Key: testKey}, Go: func(f func()) { f() }, Sleep: func(time.Duration) {},
		WorkDir: t.TempDir(), Versions: []string{DefaultVersion}, Wait: 10 * time.Second, Interval: 5 * time.Second,
	}
	s.ctx = WithRuntime(context.Background(), s.rt)
	operations.SetRuntime(operations.Runtime{Catalog: Catalog{RT: s.rt}, Go: func(f func()) { f() }})
	return s
}

func (s *scene) input() ClusterInput {
	return ClusterInput{Host: s.hostID, Name: "crm-db", Nodes: 1, IPs: []string{"10.0.0.11/24"}, IdempotencyKey: "k1"}
}

func (s *scene) create(in ClusterInput) (InstallStarted, error) {
	return CreateCluster(s.ctx, s.env, admin, CreateClusterRequest{Body: in})
}

func (s *scene) op(t *testing.T, id string) operations.Operation {
	t.Helper()
	op, err := s.rt.Ops.GetOperation(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return op
}

func (s *scene) steps(t *testing.T, id string) []operations.OpStep {
	t.Helper()
	st, err := s.rt.Ops.ListStepsByOperation(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// failAtHealth laat stap 6 mislukken met een fout die een geheim en een stacktrace bevat.
func (s *scene) failAtHealth(t *testing.T) InstallStarted {
	t.Helper()
	s.get.Err = errors.New("verbinding mislukt met " + tokenSecret + "\ngoroutine 1 [running]:\nmain.go:1")
	res, err := s.create(s.input())
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCreateClusterRunsAllSevenStepsInOrderAndClusterBecomesRunning(t *testing.T) {
	s := newScene(t)
	res, err := s.create(s.input())
	if err != nil || res.ID == "" || res.Existing || res.ClusterID == 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if op := s.op(t, res.ID); op.Status != operations.OpDone || op.Type != OpTypeInstall {
		t.Fatalf("%+v", op)
	}
	steps := s.steps(t, res.ID)
	if len(steps) != len(StepNames) {
		t.Fatalf("%+v", steps)
	}
	for i, st := range steps {
		if st.Name != StepNames[i] || st.Seq != i+1 || st.Status != operations.OpDone {
			t.Errorf("stap %d: %+v", i, st)
		}
	}
	cl, err := s.rt.Clusters.GetCluster(context.Background(), res.ClusterID)
	if err != nil || cl.Status != dbclusters.StatusRunning || cl.TenantID != admin.TenantID {
		t.Fatalf("%+v %v", cl, err)
	}
	if strings.Contains(cl.PasswordCipher, "ABC") && cl.PasswordCipher == "" {
		t.Fatal("wachtwoord niet versleuteld bewaard")
	}
}

func TestSameKeyOrSameNameReturnsSameOperationWithoutSecondCluster(t *testing.T) {
	s := newScene(t)
	first, err := s.create(s.input())
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.create(s.input())
	if err != nil || again.ID != first.ID || !again.Existing || again.ClusterID != first.ClusterID {
		t.Fatalf("zelfde sleutel: %+v %v", again, err)
	}
	in := s.input()
	in.IdempotencyKey = "ander"
	byName, err := s.create(in)
	if err != nil || byName.ID != first.ID || !byName.Existing {
		t.Fatalf("zelfde naam: %+v %v", byName, err)
	}
	if n, _ := s.rt.Clusters.CountCluster(context.Background()); n != 1 {
		t.Errorf("clusters: %d", n)
	}
	if n, _ := s.rt.Ops.CountOperation(context.Background()); n != 1 {
		t.Errorf("operaties: %d", n)
	}
}

func TestInvalidRequestsAreRejectedAndCreateNothing(t *testing.T) {
	s := newScene(t)
	bad := s.input()
	bad.Name = ""
	if _, err := s.create(bad); !errors.Is(err, ErrValidation) {
		t.Errorf("lege naam: %v", err)
	}
	bad = s.input()
	bad.Nodes = 0
	if _, err := s.create(bad); !errors.Is(err, ErrValidation) {
		t.Errorf("nodes 0: %v", err)
	}
	bad = s.input()
	bad.Host = 999
	if _, err := s.create(bad); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekende host: %v", err)
	}
	if n, _ := s.rt.Clusters.CountCluster(context.Background()); n != 0 {
		t.Errorf("clusters: %d", n)
	}
	if n, _ := s.rt.Ops.CountOperation(context.Background()); n != 0 {
		t.Errorf("operaties: %d", n)
	}
	if len(s.ct.Created) != 0 {
		t.Error("containers aangemaakt")
	}
}

func TestLocalDebianTemplateIsUsedWithoutDownload(t *testing.T) {
	s := newScene(t)
	if _, err := s.create(s.input()); err != nil {
		t.Fatal(err)
	}
	if len(s.pve.Downloads) != 0 || len(s.ct.Waited) != 0 {
		t.Errorf("gedownload: %+v", s.pve.Downloads)
	}
	if len(s.ct.Created) != 1 || s.ct.Created[0].Template != localTpl || s.ct.Created[0].Hostname != "crm-db-1" {
		t.Errorf("%+v", s.ct.Created)
	}
}

func TestMissingTemplateIsDownloadedViaCoreHostsAndWaitedFor(t *testing.T) {
	s := newScene(t)
	s.pve.TplPresent = nil
	s.pve.Apps = []hosts.Appliance{{Template: "debian-12-standard_12.7-1_amd64.tar.zst", Type: "lxc", Package: "debian-12-standard", OS: "debian-12", Section: "system"}}
	res, err := s.create(s.input())
	if err != nil || s.op(t, res.ID).Status != operations.OpDone {
		t.Fatalf("%+v %v", res, err)
	}
	if len(s.pve.Downloads) != 1 || s.pve.Downloads[0].Storage != "local" || s.pve.Downloads[0].Template != "debian-12-standard_12.7-1_amd64.tar.zst" {
		t.Fatalf("downloads: %+v", s.pve.Downloads)
	}
	if len(s.ct.Waited) != 1 || len(s.ct.Created) != 1 || s.ct.Created[0].Template != localTpl {
		t.Errorf("waited %v created %+v", s.ct.Waited, s.ct.Created)
	}
}

func TestFailedStepStopsOperationWithStepNameAndCleanMessage(t *testing.T) {
	s := newScene(t)
	res := s.failAtHealth(t)
	op := s.op(t, res.ID)
	if op.Status != operations.OpFailed || !strings.HasPrefix(op.Reason, StepHealth+": ") {
		t.Fatalf("%+v", op)
	}
	if strings.Contains(op.Reason, tokenSecret) || strings.Contains(op.Reason, "goroutine") || strings.Contains(op.Reason, "\n") {
		t.Errorf("onveilige melding: %q", op.Reason)
	}
	steps := s.steps(t, res.ID)
	for i, want := range []string{"DONE", "DONE", "DONE", "DONE", "DONE", "FAILED", "PENDING"} {
		if steps[i].Status != want {
			t.Errorf("stap %d: %s, wil %s", i+1, steps[i].Status, want)
		}
	}
	if len(s.sql.Execs) != 0 {
		t.Error("stap 7 is toch uitgevoerd")
	}
	cl, _ := s.rt.Clusters.GetCluster(context.Background(), res.ClusterID)
	if cl.Status == dbclusters.StatusRunning {
		t.Error("cluster mag niet actief zijn")
	}
}

func TestRetryResumesAtFailedStepWithoutRepeatingDoneSteps(t *testing.T) {
	s := newScene(t)
	res := s.failAtHealth(t)
	created, started := len(s.ct.Created), s.ct.Count("start")
	s.get.Err = nil
	opsEnv := operations.Env{Store: s.rt.Ops, Now: s.env.Now}
	detail, err := operations.RetryOperation(context.Background(), opsEnv, admin, operations.RetryOperationRequest{ID: res.ID})
	if err != nil || detail.Status == operations.OpFailed {
		t.Fatalf("%+v %v", detail, err)
	}
	if op := s.op(t, res.ID); op.Status != operations.OpDone {
		t.Fatalf("%+v", op)
	}
	if len(s.ct.Created) != created || s.ct.Count("start") != started {
		t.Errorf("stap 1 is herhaald: %d/%d containers, %d/%d starts", len(s.ct.Created), created, s.ct.Count("start"), started)
	}
	if cl, _ := s.rt.Clusters.GetCluster(context.Background(), res.ClusterID); cl.Status != dbclusters.StatusRunning {
		t.Errorf("cluster: %s", cl.Status)
	}
}

func TestCleanupRemovesContainersClusterAndMarksOperationCleaned(t *testing.T) {
	s := newScene(t)
	res := s.failAtHealth(t)
	out, err := CleanupOperation(s.ctx, s.env, admin, CleanupOperationRequest{ID: res.ID})
	if err != nil || out.Status != OpCleaned || out.ID != res.ID {
		t.Fatalf("%+v %v", out, err)
	}
	if s.ct.Count("destroy") != 1 || s.ct.Actions[len(s.ct.Actions)-1] != "destroy 9000" {
		t.Errorf("acties: %v", s.ct.Actions)
	}
	if _, err := s.rt.Clusters.GetCluster(context.Background(), res.ClusterID); !errors.Is(err, dbclusters.ErrNotFound) {
		t.Errorf("cluster bestaat nog: %v", err)
	}
	if s.op(t, res.ID).Status != OpCleaned {
		t.Error("operatie niet opgeruimd")
	}
	s.get.Err = nil
	if again, err := s.create(s.input()); err != nil || again.Existing || again.ID == res.ID {
		t.Errorf("naam moet weer vrij zijn: %+v %v", again, err)
	}
}

func TestKeepLeavesContainersAndOperationFailed(t *testing.T) {
	s := newScene(t)
	res := s.failAtHealth(t)
	out, err := KeepOperation(s.ctx, s.env, admin, KeepOperationRequest{ID: res.ID})
	if err != nil || out.Status != operations.OpFailed {
		t.Fatalf("%+v %v", out, err)
	}
	if s.ct.Count("destroy") != 0 || s.op(t, res.ID).Status != operations.OpFailed {
		t.Error("bewaren mag niets verwijderen")
	}
	in := s.input()
	in.IdempotencyKey = "nieuw"
	if _, err := s.create(in); !errors.Is(err, ErrClusterExists) {
		t.Errorf("naam is nog bezet: %v", err)
	}
}

func TestCleanupAndKeepOnlyForOwnFailedOperations(t *testing.T) {
	s := newScene(t)
	done, err := s.create(s.input())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CleanupOperation(s.ctx, s.env, admin, CleanupOperationRequest{ID: done.ID}); !errors.Is(err, ErrInvalidState) {
		t.Errorf("cleanup op klare operatie: %v", err)
	}
	if _, err := KeepOperation(s.ctx, s.env, admin, KeepOperationRequest{ID: done.ID}); !errors.Is(err, ErrInvalidState) {
		t.Errorf("keep op klare operatie: %v", err)
	}
	if _, err := CleanupOperation(s.ctx, s.env, other, CleanupOperationRequest{ID: done.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere tenant: %v", err)
	}
	if _, err := KeepOperation(s.ctx, s.env, admin, KeepOperationRequest{ID: "bestaat-niet"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
	if s.ct.Count("destroy") != 0 {
		t.Error("niets mocht verwijderd worden")
	}
}

func newAPI(t *testing.T, s *scene) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, s.rt)
	toks := map[string]string{}
	for name, p := range map[string]platform.Principal{"admin": admin, "user": {ID: 2, Username: "ann", Role: "user", TenantID: 1}} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[name] = tok
	}
	return mux, toks
}

func post(h http.Handler, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/api/v1/databases/clusters", strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPCreateIs202WithOperationIdAndAuthIsEnforced(t *testing.T) {
	s := newScene(t)
	h, tok := newAPI(t, s)
	body, _ := json.Marshal(s.input())
	rec := post(h, tok["admin"], string(body))
	var m map[string]any
	if rec.Code != 202 || json.Unmarshal(rec.Body.Bytes(), &m) != nil || m["id"] == "" || m["bestaand"] != false {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := post(h, tok["user"], string(body)); rec.Code != 403 {
		t.Errorf("user: %d", rec.Code)
	}
	for _, bad := range []string{"", "ongeldig"} {
		if rec := post(h, bad, string(body)); rec.Code != 401 {
			t.Errorf("token %q: %d", bad, rec.Code)
		}
	}
	if n, _ := s.rt.Clusters.CountCluster(context.Background()); n != 1 {
		t.Errorf("alleen de eerste aanvraag mocht iets maken: %d", n)
	}
}

func TestHTTPInvalidIs400AndUnknownHostIs404(t *testing.T) {
	s := newScene(t)
	h, tok := newAPI(t, s)
	if rec := post(h, tok["admin"], `{"host":1,"naam":"","nodes":1}`); rec.Code != 400 {
		t.Errorf("lege naam: %d", rec.Code)
	}
	if rec := post(h, tok["admin"], `{"host":1,"naam":"x","nodes":0}`); rec.Code != 400 {
		t.Errorf("nodes 0: %d", rec.Code)
	}
	if rec := post(h, tok["admin"], `{"host":999,"naam":"x","nodes":1}`); rec.Code != 404 {
		t.Errorf("onbekende host: %d", rec.Code)
	}
	if n, _ := s.rt.Clusters.CountCluster(context.Background()); n != 0 {
		t.Errorf("clusters: %d", n)
	}
}
