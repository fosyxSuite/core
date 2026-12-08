package hosts

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const tplFile = "debian-12-standard_12.7-1_amd64.tar.zst"

func tplFake() *FakeAdapter {
	return &FakeAdapter{
		Snap: SampleSnapshot(),
		Apps: []Appliance{
			{Template: tplFile, Package: "debian-12-standard", Type: "lxc", Version: "12.7-1", Description: "Debian 12", Size: 123},
			{Template: "ubuntu-24.04-standard_24.04-2_amd64.tar.zst", Package: "ubuntu-24.04-standard", Type: "lxc", Version: "24.04-2", Description: "Ubuntu 24.04"},
		},
		TplStor:    []string{"local"},
		TplPresent: map[string][]string{},
	}
}

// tplSetup registreert een host (via CreateHost) en geeft context, omgeving en host-id.
func tplSetup(t *testing.T, fake *FakeAdapter) (context.Context, Env, int64) {
	t.Helper()
	ctx := WithRuntime(context.Background(), Runtime{Adapter: fake, Key: testKey})
	env := NewTestEnv(t0)
	v, err := create(ctx, env, goodInput())
	if err != nil {
		t.Fatal(err)
	}
	return ctx, env, v.ID
}

func TestListTemplatesFiltersByNameCaseInsensitive(t *testing.T) {
	ctx, env, id := tplSetup(t, tplFake())
	got, err := ListTemplates(ctx, env, admin, ListTemplatesRequest{ID: id, Q: "DEBIAN"})
	if err != nil || len(got) != 1 || got[0].Naam != tplFile || got[0].Versie != "12.7-1" || got[0].Omschrijving != "Debian 12" || got[0].Grootte != 123 {
		t.Fatalf("%+v %v", got, err)
	}
	all, err := ListTemplates(ctx, env, admin, ListTemplatesRequest{ID: id, Q: ""})
	if err != nil || len(all) != 2 {
		t.Fatalf("lege q geeft alles: %+v %v", all, err)
	}
	none, err := ListTemplates(ctx, env, admin, ListTemplatesRequest{ID: id, Q: "zzz"})
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("geen treffers: %+v %v", none, err)
	}
}

func TestListTemplatesUsesDecryptedTokenOfThatHost(t *testing.T) {
	fake := tplFake()
	ctx, env, id := tplSetup(t, fake)
	if _, err := ListTemplates(ctx, env, admin, ListTemplatesRequest{ID: id}); err != nil {
		t.Fatal(err)
	}
	if fake.LastCon.TokenSecret != secret || fake.LastCon.Address != "https://pve.local:8006" || fake.LastCon.TokenID != "root@pam!core" {
		t.Fatalf("adapter kreeg %v", fake.LastCon)
	}
}

func TestListTemplatesUnknownHostIsNotFoundWithoutProxmoxCall(t *testing.T) {
	fake := tplFake()
	ctx, env, _ := tplSetup(t, fake)
	n := fake.Calls
	if _, err := ListTemplates(ctx, env, admin, ListTemplatesRequest{ID: 99}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
	if fake.Calls != n {
		t.Fatal("Proxmox is aangeroepen voor een onbekende host")
	}
}

func TestListTemplatesMapsProxmoxFailuresAndNeverShowsSecret(t *testing.T) {
	cases := []struct {
		in   error
		want error
	}{
		{ErrHostUnreachable, ErrHostUnreachable},
		{context.DeadlineExceeded, ErrHostUnreachable},
		{ErrTokenInvalid, ErrTemplateRights},
		{errors.New("kapot " + secret), ErrProxmoxFailed},
	}
	for _, c := range cases {
		fake := tplFake()
		ctx, env, id := tplSetup(t, fake)
		fake.AppsE = c.in
		_, err := ListTemplates(ctx, env, admin, ListTemplatesRequest{ID: id})
		if !errors.Is(err, c.want) || strings.Contains(err.Error(), secret) {
			t.Errorf("%v: %v (wil %v)", c.in, err, c.want)
		}
	}
}

func TestListTemplatesWithoutKeyIsErrNoKey(t *testing.T) {
	fake := tplFake()
	ctx, env, id := tplSetup(t, fake)
	noKey := WithRuntime(context.Background(), Runtime{Adapter: fake})
	_ = ctx
	if _, err := ListTemplates(noKey, env, admin, ListTemplatesRequest{ID: id}); !errors.Is(err, ErrNoKey) {
		t.Fatalf("%v", err)
	}
}

func download(ctx context.Context, env Env, id int64, tpl, storage string) (TemplateDownloadResult, error) {
	return DownloadTemplate(ctx, env, admin, DownloadTemplateRequest{ID: id, Body: TemplateDownloadInput{Template: tpl, Storage: storage}})
}

func TestDownloadTemplateStartsDownloadAndReturnsTaskID(t *testing.T) {
	fake := tplFake()
	ctx, env, id := tplSetup(t, fake)
	res, err := download(ctx, env, id, " "+tplFile+" ", "local")
	if err != nil || res.Status != TemplateStarted || res.TaskID != "UPID:pve:0001:download" || res.Template != tplFile || res.Storage != "local" {
		t.Fatalf("%+v %v", res, err)
	}
	if len(fake.Downloads) != 1 || fake.Downloads[0] != (DownloadCall{Storage: "local", Template: tplFile}) {
		t.Fatalf("%+v", fake.Downloads)
	}
}

func TestDownloadTemplateAlreadyPresentDoesNotDownload(t *testing.T) {
	fake := tplFake()
	fake.TplPresent["local"] = []string{TemplateVolID("local", tplFile)}
	ctx, env, id := tplSetup(t, fake)
	res, err := download(ctx, env, id, tplFile, "local")
	if err != nil || res.Status != TemplateAlreadyPresent || res.TaskID != "" {
		t.Fatalf("%+v %v", res, err)
	}
	if len(fake.Downloads) != 0 {
		t.Fatalf("er is toch gedownload: %+v", fake.Downloads)
	}
}

func TestDownloadTemplateEmptyInputIs400BeforeAnyProxmoxCall(t *testing.T) {
	fake := tplFake()
	ctx, env, id := tplSetup(t, fake)
	n := fake.Calls
	_, err := download(ctx, env, id, "", " ")
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || fe.Fields["template"] == "" || fe.Fields["storage"] == "" {
		t.Fatalf("%v", err)
	}
	if fake.Calls != n {
		t.Fatal("Proxmox is aangeroepen bij lege invoer")
	}
}

func TestDownloadTemplateUnknownTemplateOrStorageIs400AndNothingDownloads(t *testing.T) {
	fake := tplFake()
	ctx, env, id := tplSetup(t, fake)
	_, err := download(ctx, env, id, "bestaat-niet.tar.zst", "local")
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || fe.Fields["template"] == "" || fe.Fields["storage"] != "" {
		t.Fatalf("template: %v", err)
	}
	_, err = download(ctx, env, id, tplFile, "nvme")
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || fe.Fields["storage"] == "" || fe.Fields["template"] != "" {
		t.Fatalf("storage: %v", err)
	}
	if len(fake.Downloads) != 0 {
		t.Fatalf("%+v", fake.Downloads)
	}
}

func TestDownloadTemplateUnknownHostIs404(t *testing.T) {
	fake := tplFake()
	ctx, env, _ := tplSetup(t, fake)
	if _, err := download(ctx, env, 99, tplFile, "local"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
	if len(fake.Downloads) != 0 {
		t.Fatal("download voor onbekende host")
	}
}

func TestDownloadTemplateMapsProxmoxFailuresToReadable502Errors(t *testing.T) {
	type setter func(f *FakeAdapter, e error)
	steps := map[string]setter{
		"catalogus": func(f *FakeAdapter, e error) { f.AppsE = e },
		"opslag":    func(f *FakeAdapter, e error) { f.TplStorE = e },
		"inhoud":    func(f *FakeAdapter, e error) { f.TplListE = e },
		"download":  func(f *FakeAdapter, e error) { f.DownE = e },
	}
	cases := []struct {
		in   error
		want error
	}{
		{ErrHostUnreachable, ErrHostUnreachable},
		{ErrTokenInvalid, ErrTemplateRights},
		{errors.New("status 500 " + secret), ErrProxmoxFailed},
	}
	for name, set := range steps {
		for _, c := range cases {
			fake := tplFake()
			ctx, env, id := tplSetup(t, fake)
			set(fake, c.in)
			_, err := download(ctx, env, id, tplFile, "local")
			if !errors.Is(err, c.want) || strings.Contains(err.Error(), secret) {
				t.Errorf("%s %v: %v (wil %v)", name, c.in, err, c.want)
			}
			if len(fake.Downloads) != 0 {
				t.Errorf("%s: toch gedownload", name)
			}
		}
	}
	if !strings.Contains(ErrTemplateRights.Error(), "Datastore.AllocateTemplate") {
		t.Error("melding noemt het recht Datastore.AllocateTemplate niet")
	}
}
