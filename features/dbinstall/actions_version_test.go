package dbinstall

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyx-platform/features/operations"
)

func TestCreateClusterUnknownVersionIs400ListsVersionsAndDownloadsNothing(t *testing.T) {
	s := newScene(t)
	y := newYBServer(t, tarData, sha1Hex(tarData))
	s.rt.Fetcher = y.fetcher(DefaultVersion)
	s.ctx = WithRuntime(context.Background(), s.rt)
	in := s.input()
	in.Version = "2025.1"
	_, err := s.create(in)
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) {
		t.Fatalf("%v", err)
	}
	if msg := fe.Fields["version"]; !strings.Contains(msg, "2025.1") || !strings.Contains(msg, DefaultVersion) {
		t.Fatalf("melding %q", msg)
	}
	if y.hits() != 0 {
		t.Fatal("er mag niets gedownload worden")
	}
	if list, _ := s.rt.Clusters.ListCluster(context.Background(), 10, 0); len(list) != 0 {
		t.Fatalf("er mag geen cluster zijn aangemaakt: %+v", list)
	}
}

func TestInstallWithDefaultVersionDownloadsFromCatalogFetcherAndSucceeds(t *testing.T) {
	s := newScene(t)
	y := newYBServer(t, tarData, sha1Hex(tarData)+"  yugabyte.tar.gz\n")
	s.rt.Fetcher = y.fetcher(DefaultVersion)
	s.ctx = WithRuntime(context.Background(), s.rt)
	operations.SetRuntime(operations.Runtime{Catalog: Catalog{RT: s.rt}, Go: func(f func()) { f() }})
	res, err := s.create(s.input())
	if err != nil {
		t.Fatal(err)
	}
	if op := s.op(t, res.ID); op.Status != operations.OpDone {
		t.Fatalf("%+v", op)
	}
	for _, st := range s.steps(t, res.ID) {
		if st.Name == StepInstall && st.Status != operations.OpDone {
			t.Fatalf("%+v", st)
		}
	}
	if y.hits() != 1 {
		t.Fatalf("tarball %d keer opgevraagd", y.hits())
	}
}

func TestInstallWithWrongChecksumFailsStepWithChecksumMessage(t *testing.T) {
	s := newScene(t)
	y := newYBServer(t, tarData, sha1Hex([]byte("anders")))
	s.rt.Fetcher = y.fetcher(DefaultVersion)
	s.ctx = WithRuntime(context.Background(), s.rt)
	operations.SetRuntime(operations.Runtime{Catalog: Catalog{RT: s.rt}, Go: func(f func()) { f() }})
	res, err := s.create(s.input())
	if err != nil {
		t.Fatal(err)
	}
	if op := s.op(t, res.ID); op.Status != operations.OpFailed || !strings.Contains(op.Reason, "checksum klopt niet") {
		t.Fatalf("%+v", op)
	}
}
