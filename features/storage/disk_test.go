package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fixedNow = func() time.Time { return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC) }

func TestDiskStorageConformance(t *testing.T) {
	RunConformance(t, func(t *testing.T) Storage {
		return NewDiskStorage(t.TempDir(), fixedNow)
	})
}

func countFiles(t *testing.T, dir string) (files []string) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	return files
}

func TestDiskLayoutPerTenantUnderDataDir(t *testing.T) {
	dir := t.TempDir()
	s := NewDiskStorage(dir, fixedNow)
	info := mustPut(t, s, "acme", "a/b.txt", "hallo", "text/plain")
	if !info.CreatedAt.Equal(fixedNow()) {
		t.Fatalf("created_at = %v", info.CreatedAt)
	}
	files := countFiles(t, filepath.Join(dir, "storage", "acme"))
	if len(files) != 2 {
		t.Fatalf("bestanden = %v", files)
	}
	for _, f := range files {
		if strings.Contains(f, "..") || strings.Contains(filepath.Base(f), ".tmp") {
			t.Fatalf("onverwacht bestand %q", f)
		}
	}
}

func TestDiskInvalidPathWritesNothing(t *testing.T) {
	dir := t.TempDir()
	s := NewDiskStorage(dir, fixedNow)
	for _, p := range []string{"", "../x", "/abs", "a\x00b"} {
		s.Put(context.Background(), "acme", p, strings.NewReader("x"), "text/plain")
	}
	if f := countFiles(t, dir); len(f) != 0 {
		t.Fatalf("bestanden = %v", f)
	}
}

func TestDiskFailedPutLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	s := NewDiskStorage(dir, fixedNow)
	mustPut(t, s, "acme", "f", "ok", "text/plain")
	s.Put(context.Background(), "acme", "f", &failingReader{n: 50}, "text/plain")
	s.Put(context.Background(), "acme", "nieuw", &failingReader{n: 50}, "text/plain")
	if f := countFiles(t, dir); len(f) != 2 {
		t.Fatalf("bestanden = %v", f)
	}
}

func TestDiskQuotaExceededLeavesNoFilesNorTempFile(t *testing.T) {
	dir := t.TempDir()
	s := NewDiskStorage(dir, fixedNow)
	s.SetQuota("acme", 3)
	mustPut(t, s, "acme", "f", "ab", "text/plain")
	before := len(countFiles(t, dir))
	_, err := s.Put(context.Background(), "acme", "f", strings.NewReader("abc"), "text/plain")
	if err != ErrQuotumVol {
		t.Fatalf("err = %v", err)
	}
	s.Put(context.Background(), "acme", "nieuw", strings.NewReader("abcd"), "text/plain")
	if f := countFiles(t, dir); len(f) != before {
		t.Fatalf("bestanden = %v", f)
	}
	if _, err := os.Stat(filepath.Join(dir, "storage", "acme", ObjectDirName("nieuw"))); !os.IsNotExist(err) {
		t.Fatalf("objectmap van geweigerde upload bestaat: %v", err)
	}
}

func TestDiskDefaultQuotaIsConfigurable(t *testing.T) {
	s := NewDiskStorage(t.TempDir(), fixedNow)
	s.SetDefaultQuota(7)
	s.SetDefaultQuota(0) // genegeerd
	wantUsage(t, s, "a", 0, 7)
	s.SetQuota("a", 20)
	wantUsage(t, s, "a", 0, 20)
	wantUsage(t, s, "b", 0, 7)
	if err := s.SetQuota("../x", 5); err == nil {
		t.Fatal("ongeldige tenant moet fout geven")
	}
}
