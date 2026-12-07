package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// composeAPIEnv extrae el bloque services.api.environment de docker-compose.yml
// (formato "KEY: valor" plano) sin depender de una librería YAML.
func composeAPIEnv(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{}
	inAPI, inEnv := false, false
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		switch {
		case indent == 2:
			inAPI = trimmed == "api:"
			inEnv = false
		case inAPI && indent == 4:
			inEnv = trimmed == "environment:"
		case inAPI && inEnv && indent == 6:
			k, v, ok := strings.Cut(trimmed, ":")
			if !ok {
				continue
			}
			env[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return env
}

func TestDockerComposeEnvPassesValidate(t *testing.T) {
	env := composeAPIEnv(t)
	if len(env) == 0 {
		t.Fatal("no se encontró services.api.environment en docker-compose.yml")
	}
	// Aislar del entorno de la máquina: solo cuentan las variables del compose.
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if k != "" && !strings.HasPrefix(k, "=") {
			t.Setenv(k, "")
		}
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
	t.Chdir(t.TempDir()) // evita que Load() lea un .env local

	cfg := Load()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("docker-compose.yml no pasa Config.Validate(): %v", err)
	}
	if cfg.Database.Host != "db" {
		t.Fatalf("DB host=%q, want db", cfg.Database.Host)
	}
}
