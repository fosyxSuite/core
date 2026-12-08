package hosts

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestStatusErrorMapsForbiddenAndUnauthorized(t *testing.T) {
	if err := StatusError(http.StatusForbidden); !errors.Is(err, ErrTokenForbidden) || !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("403: %v", err)
	}
	if err := StatusError(http.StatusUnauthorized); !errors.Is(err, ErrTokenInvalid) || errors.Is(err, ErrTokenForbidden) {
		t.Fatalf("401: %v", err)
	}
	if err := StatusError(http.StatusOK); err != nil {
		t.Fatalf("200: %v", err)
	}
}

func TestProbeHostSeparatesMissingRightsFromBadTokenAndUnreachable(t *testing.T) {
	cases := []struct {
		name     string
		check    error
		capacity error
		wantErr  error
	}{
		{"alles goed", nil, nil, nil},
		{"403 bij check", ErrTokenForbidden, nil, nil},
		{"403 bij capaciteit", nil, ErrTokenForbidden, nil},
		{"401", ErrTokenInvalid, nil, ErrTokenInvalid},
		{"onbereikbaar", ErrHostUnreachable, nil, ErrHostUnreachable},
		{"time-out", context.DeadlineExceeded, nil, ErrHostUnreachable},
		{"onbekende fout", errors.New("boem"), nil, ErrHostUnreachable},
	}
	for _, c := range cases {
		fake := &FakeAdapter{Snap: SampleSnapshot(), CheckE: c.check, CapE: c.capacity}
		snap, err := probeHost(context.Background(), fake, Conn{})
		if c.wantErr == nil {
			if err != nil || snap.Storage == nil || snap.Network == nil {
				t.Fatalf("%s: %+v %v", c.name, snap, err)
			}
			continue
		}
		if !errors.Is(err, c.wantErr) || (c.wantErr == ErrHostUnreachable && errors.Is(err, ErrTokenInvalid)) {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
}
