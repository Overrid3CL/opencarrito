package config

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

// El DSN generado tiene que sobrevivir al parser real de pgx: usuario,
// contraseña y base de datos deben quedar en los campos correctos.
func TestDatabaseConfig_DSN_ParsedByPgx(t *testing.T) {
	cases := []struct{ name, password string }{
		{"vacia", ""},
		{"simple", "secret"},
		{"con espacios", "a b c"},
		{"con comilla", "it's"},
		{"con backslash", `a\b`},
		{"mixta", `p a's\s`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := DatabaseConfig{Host: "db", Port: "5433", User: "app", Password: tc.password, Name: "opencarrito", SSLMode: "disable"}
			pc, err := pgx.ParseConfig(d.DSN())
			if err != nil {
				t.Fatalf("ParseConfig(%q): %v", d.DSN(), err)
			}
			if pc.Password != tc.password || pc.Database != "opencarrito" || pc.User != "app" || pc.Host != "db" || pc.Port != 5433 {
				t.Fatalf("parsed = user=%q pass=%q db=%q host=%q port=%d", pc.User, pc.Password, pc.Database, pc.Host, pc.Port)
			}
		})
	}
}
