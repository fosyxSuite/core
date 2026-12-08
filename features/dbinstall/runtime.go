package dbinstall

import (
	"context"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/operations"
)

// Runtime is wat de acties en stappen naast Env nodig hebben. MountWith zet hem per verzoek in de context;
// tests vullen hem met geheugenopslag en de nepimplementaties uit fake.go.
type Runtime struct {
	Jobs       Store // InstallJob-opslag; actie en catalogus gebruiken deze (niet Env.Store)
	Hosts      hosts.Store
	HostsRT    hosts.Runtime // Proxmox-adapter (templates) en sleutel van Core-hosts
	Clusters   dbclusters.Store
	Ops        operations.Store
	Containers Containers
	Exec       Exec
	Fetcher    Fetcher
	HTTP       Getter
	SQL        YSQL
	Sealer     Sealer
	Go         func(func())        // nil = go f(); tests: f() (synchroon)
	Sleep      func(time.Duration) // nil = time.Sleep
	WorkDir    string              // map op de host voor tijdelijke bestanden (pct push, tarball)
	Versions   []string            // ondersteunde YugabyteDB-versies
	Timeout    time.Duration       // wachttijd per Proxmox-taak; 0 = 5 minuten
	Wait       time.Duration       // totale wachttijd van stap 6; 0 = 3 minuten
	Interval   time.Duration       // pauze tussen pogingen in stap 6; 0 = 5 seconden
	StepsHook  func(Params) []operations.StepDef
	Getenv     func(string) string // nil = os.Getenv; leest TEST_MODE, APP_ENV en DBINSTALL_FAIL_STEP
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; ontbreekt er iets essentieels, dan volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Jobs == nil || rt.Hosts == nil || rt.Clusters == nil || rt.Ops == nil || rt.HostsRT.Adapter == nil {
		return Runtime{}, errors.New("dbinstall: runtime ontbreekt")
	}
	return rt, nil
}

func (rt Runtime) sleep(d time.Duration) {
	if rt.Sleep != nil {
		rt.Sleep(d)
		return
	}
	time.Sleep(d)
}

func (rt Runtime) timeout() time.Duration {
	if rt.Timeout > 0 {
		return rt.Timeout
	}
	return 5 * time.Minute
}

// Params is alles wat één installatie nodig heeft (BuildParams maakt hem uit het cluster-ID).
type Params struct {
	Runtime
	Conn      hosts.Conn // verbinding met het ontsleutelde token van de host
	Job       InstallJob
	ClusterID int64
	Template  string // volume-ID dat stap 1 zelf kiest
}

// Secrets zijn de waarden die nooit in een melding of log mogen staan.
func (p Params) Secrets() []string {
	if p.Conn.TokenSecret == "" {
		return nil
	}
	return []string{p.Conn.TokenSecret}
}

type stepFn func(ctx context.Context, p Params, log func(level, msg string)) error

// Steps geeft de 7 stappen in vaste volgorde, allemaal hervatbaar. Een fout van een stap wordt een melding via FailureMessage.
func Steps(p Params) []operations.StepDef {
	table := []struct {
		name string
		f    stepFn
	}{
		{StepContainers, createContainers}, {StepSystem, configureSystems}, {StepInstall, installYugabyte},
		{StepFirstNode, startFirstNode}, {StepJoin, joinNodes}, {StepHealth, checkHealth}, {StepDatabase, createDatabase},
	}
	defs := make([]operations.StepDef, 0, len(table))
	for i, s := range table {
		defs = append(defs, operations.StepDef{Name: s.name, Resumable: true, Run: wrapStep(i+1, s.name, s.f, p)})
	}
	return defs
}

func wrapStep(seq int, name string, f stepFn, p Params) operations.StepFunc {
	return func(ctx context.Context, log func(level, msg string)) error {
		err := forcedFailure(p, seq, name)
		if err == nil {
			err = f(ctx, p, log)
		}
		if err != nil {
			return errors.New(FailureMessage(name, err, p.Secrets()))
		}
		return nil
	}
}

// forcedOnce onthoudt per operatie en stap dat de testfout al is gegeven, zodat 'Opnieuw proberen' daarna slaagt.
var forcedOnce sync.Map

// forcedFailure geeft een fout als de testmodus deze stap bewust laat falen (ShouldForceFail), eenmalig per operatie en stap.
func forcedFailure(p Params, seq int, name string) error {
	get := p.Getenv
	if get == nil {
		get = os.Getenv
	}
	if !ShouldForceFail(get, seq, name) {
		return nil
	}
	if _, seen := forcedOnce.LoadOrStore(p.Job.OperationID+"/"+name, true); seen {
		return nil
	}
	return errors.New("testmodus: stap bewust laten falen (DBINSTALL_FAIL_STEP)")
}

// Catalog levert de stappen van operatietype db_install aan de operations-engine.
type Catalog struct{ RT Runtime }

// StepsFor bouwt de stappen voor het cluster; andere operatietypen geven operations.ErrNoCatalog.
func (c Catalog) StepsFor(opType string, clusterID int64) ([]operations.StepDef, error) {
	if opType != OpTypeInstall {
		return nil, operations.ErrNoCatalog
	}
	p, err := BuildParams(context.Background(), c.RT, clusterID)
	if err != nil {
		return nil, err
	}
	if c.RT.StepsHook != nil {
		return c.RT.StepsHook(p), nil
	}
	return Steps(p), nil
}

// startOperation voert operatie opID uit met defs, op de achtergrond (of synchroon als rt.Go dat zo regelt).
func startOperation(rt Runtime, now func() time.Time, opID string, defs []operations.StepDef) {
	run := rt.Go
	if run == nil {
		run = func(f func()) { go f() }
	}
	run(func() {
		if err := operations.Execute(context.Background(), rt.Ops, now, opID, defs); err != nil {
			log.Printf("dbinstall: operatie %s afgebroken: %v", opID, err)
		}
	})
}

// KeySealer versleutelt geheimen met de Core-sleutel (AES-GCM, zelfde als de hosttokens).
type KeySealer struct{ Key []byte }

// Seal versleutelt plaintext.
func (s KeySealer) Seal(plaintext string) (string, error) {
	n, err := hosts.NewNonce()
	if err != nil {
		return "", err
	}
	return hosts.EncryptSecret(s.Key, plaintext, n)
}

// Open ontsleutelt token.
func (s KeySealer) Open(token string) (string, error) { return hosts.DecryptSecret(s.Key, token) }
