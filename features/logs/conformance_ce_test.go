package logs

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

// ceTenantContext vervangt in de test de tenants-middleware: de tenant van het request is die van de sessie.
func ceTenantContext(next http.Handler, kv platform.KeyValueStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if p, ok := platform.LoadSession(r.Context(), kv, tok); ok {
			r = r.WithContext(platform.WithTenant(r.Context(), platform.TenantContext{ID: p.TenantID}))
		}
		next.ServeHTTP(w, r)
	})
}

func ceUsage(root string) int64 {
	var n int64
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, dayFileExt) {
			if fi, e := d.Info(); e == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

// ceSetup is de CE-opstelling: DiskLog in een tempdir, de gegenereerde routes en een kleine limiet (4096 bytes).
func ceSetup(t *testing.T) confSetup {
	t.Helper()
	root := filepath.Join(t.TempDir(), "logs")
	cfg := DiskConfig{Dir: root, DefaultDays: 30, MaxBytes: 4096}
	disk := NewDiskLog(cfg)
	SetBackend(disk)
	t.Cleanup(func() { SetBackend(nil) })
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	build := func() http.Handler {
		mux := http.NewServeMux()
		Register(mux, deps)
		return ceTenantContext(mux, kv)
	}
	return confSetup{
		Handler: build(),
		Now:     t0,
		Token: func(tenant int64, role string) string {
			tok, _ := platform.NewToken()
			p := platform.Principal{ID: 7, Username: "u", Role: role, TenantID: tenant}
			if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
				t.Fatal(err)
			}
			return tok
		},
		SetRetention: func(tenant int64, days int) error {
			return disk.SetRetention(context.Background(), itoa(tenant), days)
		},
		Sweep: func(n time.Time) error { _, err := disk.Sweep(context.Background(), n); return err },
		Restart: func() http.Handler {
			SetBackend(NewDiskLog(cfg))
			return build()
		},
		Break: func() func() {
			away := root + ".away"
			if err := os.Rename(root, away); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(root, []byte("geen map"), 0o600); err != nil {
				t.Fatal(err)
			}
			return func() {
				_ = os.Remove(root)
				if err := os.Rename(away, root); err != nil {
					t.Fatal(err)
				}
			}
		},
		Usage: func() int64 { return ceUsage(root) },
	}
}

func itoa(n int64) string {
	return strings.TrimSpace(strings.Join([]string{time.Duration(n).String()}, "")[:len(time.Duration(n).String())-2])
}

func TestConformanceCE(t *testing.T) { runConformance(t, ceSetup) }
