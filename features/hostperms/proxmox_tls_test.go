package hostperms

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"fosyx-platform/features/hosts"
)

func tlsPerms(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"/":{"Datastore.AllocateTemplate":1}}}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestInspectFollowsSkipTLSVerifyPerHost(t *testing.T) {
	srv := tlsPerms(t)
	p := NewProxmoxPerms(false)
	info, err := p.Inspect(context.Background(), ConnLike{Address: srv.URL, SkipTLSVerify: true})
	if err != nil || len(info.Effective) != 1 {
		t.Fatalf("met skip moet slagen: %+v %v", info, err)
	}
	_, err = p.Inspect(context.Background(), ConnLike{Address: srv.URL})
	if !errors.Is(err, hosts.ErrCertInvalid) {
		t.Fatalf("zonder skip verwacht ErrCertInvalid, kreeg %v", err)
	}
}

func TestMapInspectError(t *testing.T) {
	cases := []struct {
		in   error
		want error
	}{
		{hosts.ErrCertInvalid, ErrCertInvalid},
		{hosts.ErrHostUnreachable, ErrHostUnreachable},
		{hosts.ErrTokenInvalid, ErrHostUnreachable},
		{errors.New("iets anders"), ErrHostUnreachable},
	}
	for _, c := range cases {
		if got := mapInspectError(c.in); !errors.Is(got, c.want) {
			t.Errorf("mapInspectError(%v) = %v, wil %v", c.in, got, c.want)
		}
	}
}

func TestInspectRefusedStaysUnreachable(t *testing.T) {
	srv := tlsPerms(t)
	addr := srv.URL
	srv.Close()
	_, err := NewProxmoxPerms(false).Inspect(context.Background(), ConnLike{Address: addr, SkipTLSVerify: true})
	if !errors.Is(mapInspectError(err), ErrHostUnreachable) || errors.Is(err, hosts.ErrCertInvalid) {
		t.Fatalf("geweigerd moet host_onbereikbaar blijven: %v", err)
	}
}
