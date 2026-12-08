package hosts

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var admin = platform.Principal{ID: 1, Username: "root", Role: "admin"}

func setup() (context.Context, Env, *FakeAdapter) {
	fake := &FakeAdapter{Snap: SampleSnapshot()}
	ctx := WithRuntime(context.Background(), Runtime{Adapter: fake, Key: testKey})
	return ctx, NewTestEnv(t0), fake
}

func create(ctx context.Context, env Env, in HostInput) (HostView, error) {
	return CreateHost(ctx, env, admin, CreateHostRequest{Body: in})
}

func TestCreateHostStoresEncryptedAndReturnsViewWithoutSecret(t *testing.T) {
	ctx, env, fake := setup()
	var logs bytes.Buffer
	// Herstel: zet de oorspronkelijke logger terug na deze test.
	previousOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previousOutput) })
	v, err := create(ctx, env, goodInput())
	if err != nil || v.ID == 0 || v.Naam != "pve1" || v.Status != "online" || v.Adres != "https://pve.local:8006" {
		t.Fatalf("%+v %v", v, err)
	}
	if fake.LastCon.TokenSecret != secret || fake.LastCon.Address != "https://pve.local:8006" {
		t.Fatalf("adapter kreeg %v", fake.LastCon)
	}
	h, err := env.Store.GetHost(ctx, v.ID)
	if err != nil || h.TokenSecretEnc == "" || strings.Contains(h.TokenSecretEnc, secret) {
		t.Fatalf("%+v %v", h, err)
	}
	if got, _ := DecryptSecret(testKey, h.TokenSecretEnc); got != secret {
		t.Fatalf("ontsleuteld %q", got)
	}
	if strings.Contains(logs.String(), secret) {
		t.Fatal("token in log")
	}
}

func TestCreateHostInvalidTokenIs422AndNothingStored(t *testing.T) {
	ctx, env, fake := setup()
	fake.CheckE = ErrTokenInvalid
	_, err := create(ctx, env, goodInput())
	if !errors.Is(err, ErrTokenInvalid) || strings.Contains(err.Error(), secret) {
		t.Fatalf("%v", err)
	}
	if n, _ := env.Store.CountHost(ctx); n != 0 {
		t.Fatal("host opgeslagen")
	}
}

func TestCreateHostUnreachableIs502AndNothingStored(t *testing.T) {
	for _, e := range []error{ErrHostUnreachable, context.DeadlineExceeded, errors.New("connection refused")} {
		ctx, env, fake := setup()
		fake.CheckE = e
		if _, err := create(ctx, env, goodInput()); !errors.Is(err, ErrHostUnreachable) {
			t.Fatalf("%v: %v", e, err)
		}
		if n, _ := env.Store.CountHost(ctx); n != 0 {
			t.Fatal("host opgeslagen")
		}
	}
}

func TestCreateHostCapacityFailureIsUnreachable(t *testing.T) {
	ctx, env, fake := setup()
	fake.CapE = errors.New("boem")
	if _, err := create(ctx, env, goodInput()); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("%v", err)
	}
}

func TestCreateHostEmptyFieldsListEachField(t *testing.T) {
	ctx, env, fake := setup()
	_, err := create(ctx, env, HostInput{})
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || len(fe.Fields) != 4 {
		t.Fatalf("%v", err)
	}
	if fake.Calls != 0 {
		t.Fatal("adapter mag niet worden aangeroepen")
	}
	in := goodInput()
	in.Adres = "pve local"
	if _, err = create(ctx, env, in); !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "adres:") {
		t.Fatalf("%v", err)
	}
}

func TestCreateHostWithoutKeyIsNoKey(t *testing.T) {
	fake := &FakeAdapter{Snap: SampleSnapshot()}
	ctx := WithRuntime(context.Background(), Runtime{Adapter: fake})
	if _, err := create(ctx, NewTestEnv(t0), goodInput()); !errors.Is(err, ErrNoKey) {
		t.Fatalf("%v", err)
	}
}

func TestListHostsEmptyIsNonNilAndHasNoSecret(t *testing.T) {
	ctx, env, _ := setup()
	l, err := ListHosts(ctx, env, admin, ListHostsRequest{})
	if err != nil || l == nil || len(l) != 0 {
		t.Fatalf("%v %v", l, err)
	}
	create(ctx, env, goodInput())
	if l, _ = ListHosts(ctx, env, admin, ListHostsRequest{}); len(l) != 1 || l[0].Naam != "pve1" {
		t.Fatalf("%+v", l)
	}
}

func TestGetHostOnlineGivesCapacity(t *testing.T) {
	ctx, env, _ := setup()
	v, _ := create(ctx, env, goodInput())
	d, err := GetHost(ctx, env, admin, GetHostRequest{ID: v.ID})
	if err != nil || d.Status != "online" || d.CPU.Cores != 8 || d.CPU.UsagePct != 12.5 || d.Memory.Total != 16<<30 || len(d.Storage) != 1 || len(d.Network) != 1 {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestGetHostOfflineKeepsLastKnownData(t *testing.T) {
	ctx, env, fake := setup()
	v, _ := create(ctx, env, goodInput())
	fake.CapE = ErrHostUnreachable
	later := t0.Add(time1h)
	env.Now = func() time.Time { return later }
	d, err := GetHost(ctx, env, admin, GetHostRequest{ID: v.ID})
	if err != nil || d.Status != "offline" || d.CPU.Cores != 8 || d.Memory.Used != 4<<30 {
		t.Fatalf("%+v %v", d, err)
	}
	if d.LaatstGezien == nil || !d.LaatstGezien.Equal(t0) {
		t.Fatalf("laatst gezien %v", d.LaatstGezien)
	}
	fake.CapE = nil
	if d, _ = GetHost(ctx, env, admin, GetHostRequest{ID: v.ID}); d.Status != "online" || !d.LaatstGezien.Equal(later) {
		t.Fatalf("herstel: %+v", d)
	}
}

func TestGetHostUnknownIsNotFound(t *testing.T) {
	ctx, env, _ := setup()
	if _, err := GetHost(ctx, env, admin, GetHostRequest{ID: 99}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestDeleteHostRemovesHostAndLeavesProxmoxAlone(t *testing.T) {
	ctx, env, fake := setup()
	v, _ := create(ctx, env, goodInput())
	calls := fake.Calls
	if err := DeleteHost(ctx, env, admin, DeleteHostRequest{ID: v.ID}); err != nil {
		t.Fatal(err)
	}
	if fake.Calls != calls {
		t.Fatal("verwijderen mag de adapter niet aanroepen")
	}
	if _, err := env.Store.GetHost(ctx, v.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
	if err := DeleteHost(ctx, env, admin, DeleteHostRequest{ID: v.ID}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
	if _, err := create(ctx, env, goodInput()); err != nil {
		t.Fatalf("na verwijderen opnieuw toevoegen: %v", err)
	}
}

func TestListContainersEmptyAndFilled(t *testing.T) {
	ctx, env, fake := setup()
	v, _ := create(ctx, env, goodInput())
	cs, err := ListContainers(ctx, env, admin, ListContainersRequest{ID: v.ID})
	if err != nil || cs == nil || len(cs) != 0 {
		t.Fatalf("%v %v", cs, err)
	}
	fake.Conts = []Container{{ID: 102, Name: "web", Status: "stopped"}, {ID: 101, Name: "db", Status: "running", CPUPct: 3.5, MemUsed: 100, MemTotal: 512}}
	cs, _ = ListContainers(ctx, env, admin, ListContainersRequest{ID: v.ID})
	if len(cs) != 2 || cs[0].ID != 101 || cs[0].Status != "running" || cs[0].CPUPct != 3.5 || cs[1].Status != "stopped" {
		t.Fatalf("%+v", cs)
	}
}

func TestListContainersUnreachableIs502AndMarksOffline(t *testing.T) {
	ctx, env, fake := setup()
	v, _ := create(ctx, env, goodInput())
	fake.ContE = ErrHostUnreachable
	if _, err := ListContainers(ctx, env, admin, ListContainersRequest{ID: v.ID}); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("%v", err)
	}
	if h, _ := env.Store.GetHost(ctx, v.ID); h.Status != "offline" {
		t.Fatal(h.Status)
	}
	if _, err := ListContainers(ctx, env, admin, ListContainersRequest{ID: 77}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}
