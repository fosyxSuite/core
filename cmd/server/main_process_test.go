package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
}

func httpDo(method, url, token, body string) (int, string) {
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func waitHealthy(t *testing.T, base string) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if code, _ := httpDo("GET", base+"/health", "", ""); code == 200 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("server werd niet bereikbaar")
}

func processLogin(t *testing.T, base, user, pw string) (int, map[string]any) {
	t.Helper()
	code, body := httpDo("POST", base+"/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pw+`"}`)
	var m map[string]any
	_ = json.Unmarshal([]byte(body), &m)
	return code, m
}

// TestRealServerProcessSeedsAndLogsIn bouwt cmd/server, start het als apart proces (met Redis uit REDIS_URL)
// en logt in via echte HTTP-verzoeken. Zonder REDIS_URL wordt de test overgeslagen.
func TestRealServerProcessSeedsAndLogsIn(t *testing.T) {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		t.Skip("REDIS_URL niet gezet")
	}
	bin := filepath.Join(t.TempDir(), "server")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	port := freePort(t)
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "PORT="+port, "JWT_SECRET=proces-geheim", "DB_DSN=",
		"BOOTSTRAP_ADMIN_USER=root", "BOOTSTRAP_ADMIN_PASSWORD=RootWachtwoord1",
		"TEST_ACCOUNTS=boss:AdminPw12345:admin,ann:UserPw123456:user")
	logs := &strings.Builder{}
	cmd.Stdout, cmd.Stderr = logs, logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	base := "http://127.0.0.1:" + port
	waitHealthy(t, base)

	code, m := processLogin(t, base, "root", "RootWachtwoord1")
	tok, _ := m["token"].(string)
	if code != 200 || len(tok) != 64 || m["role"] != "admin" {
		t.Fatalf("login root: %d %v", code, m)
	}
	if code, m := processLogin(t, base, "ann", "UserPw123456"); code != 200 || m["role"] != "user" {
		t.Fatalf("login ann: %d %v", code, m)
	}
	code, body := httpDo("GET", base+"/api/v1/users?limit=1&offset=0", tok, "")
	var page struct {
		Items []map[string]any `json:"items"`
		Total int              `json:"total"`
	}
	_ = json.Unmarshal([]byte(body), &page)
	if code != 200 || len(page.Items) != 1 || page.Total < 3 {
		t.Fatalf("lijst: %d %s", code, body)
	}
	if !strings.Contains(logs.String(), "startgebruikers gereed") {
		t.Errorf("log mist 'startgebruikers gereed': %s", logs.String())
	}
	for _, geheim := range []string{"RootWachtwoord1", "AdminPw12345", "UserPw123456"} {
		if strings.Contains(logs.String(), geheim) {
			t.Errorf("wachtwoord in de log")
		}
	}
}
