package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthURL(t *testing.T) {
	cases := []struct{ port, want string }{
		{"", "http://127.0.0.1:8080/healthz"},
		{"9090", "http://127.0.0.1:9090/healthz"},
		{" 7000 ", "http://127.0.0.1:7000/healthz"},
	}
	for _, c := range cases {
		got := HealthURL(func(string) string { return c.port })
		if got != c.want {
			t.Errorf("port %q: got %q, want %q", c.port, got, c.want)
		}
	}
}

func TestCheckStatus(t *testing.T) {
	for _, code := range []int{200, 503} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		}))
		err := Check(&http.Client{Timeout: time.Second}, srv.URL)
		srv.Close()
		if (code == 200) != (err == nil) {
			t.Errorf("status %d: err = %v", code, err)
		}
	}
}

func TestCheckUnreachableFails(t *testing.T) {
	if err := Check(&http.Client{Timeout: time.Second}, "http://127.0.0.1:1/healthz"); err == nil {
		t.Fatal("verwachtte een fout bij onbereikbare server")
	}
}
