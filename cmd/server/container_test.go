package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lezen %s: %v", path, err)
	}
	return string(b)
}

func TestDockerfileRunsAsNonRootWithHealthcheck(t *testing.T) {
	d := readText(t, "Dockerfile")
	m := regexp.MustCompile(`(?m)^USER\s+(\S+)`).FindStringSubmatch(d)
	if m == nil {
		t.Fatal("geen USER-regel")
	}
	if m[1] == "root" || strings.HasPrefix(m[1], "0") {
		t.Fatalf("USER is root: %s", m[1])
	}
	if !strings.Contains(d, "HEALTHCHECK") || !strings.Contains(d, "/healthcheck") {
		t.Fatal("HEALTHCHECK met /healthcheck ontbreekt")
	}
}

func TestDockerfileIsStaticMultiStage(t *testing.T) {
	d := readText(t, "Dockerfile")
	if strings.Count(d, "\nFROM ")+1 < 2 && strings.Count(d, "FROM ") < 2 {
		t.Fatal("geen multi-stage build")
	}
	if !strings.Contains(d, "CGO_ENABLED=0") {
		t.Fatal("CGO_ENABLED=0 ontbreekt")
	}
	if !strings.Contains(d, "nonroot") {
		t.Fatal("verwacht een nonroot-basis")
	}
}

func TestComposeHasAppAndRedisWithEnvOnly(t *testing.T) {
	c := readText(t, "deploy/compose/compose.yaml")
	for _, want := range []string{"redis:", "app:", "REDIS_URL", "DB_DSN", "BOOTSTRAP_ADMIN_", "LICENSE_", "NATS_URL", "FOSYXID_ISSUER"} {
		if !strings.Contains(c, want) {
			t.Errorf("compose mist %q", want)
		}
	}
	if !strings.Contains(c, "${JWT_SECRET:?") {
		t.Error("JWT_SECRET moet verplicht uit de omgeving komen")
	}
}

func TestDeployFilesHaveNoSecretsOrMySQL(t *testing.T) {
	secret := regexp.MustCompile(`(?im)(password|secret|token)\s*[:=]\s*"?[A-Za-z0-9]{6,}`)
	for _, f := range []string{"Dockerfile", "deploy/compose/compose.yaml", "deploy/compose/env.example", "deploy/README.md"} {
		s := readText(t, f)
		if secret.MatchString(s) {
			t.Errorf("%s bevat mogelijk een geheim", f)
		}
		low := strings.ToLower(s)
		if strings.Contains(low, "mysql") || strings.Contains(low, "mariadb") {
			t.Errorf("%s noemt MySQL/MariaDB", f)
		}
	}
}
