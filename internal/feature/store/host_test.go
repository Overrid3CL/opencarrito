package store_test

import (
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
)

func TestNormalizeHost_NormalizacionYEntradaQueNoEsUnDominio(t *testing.T) {
	long253 := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61)
	if len(long253) != 253 {
		t.Fatalf("longitud del host de prueba = %d, quiero 253", len(long253))
	}
	long254 := long253 + "e"
	if len(long254) != 254 {
		t.Fatalf("longitud del host de prueba = %d, quiero 254", len(long254))
	}

	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "Normalización", raw: "https://WWW.PolerasNunoa.cl:443/tienda", want: "polerasnunoa.cl"},
		{name: "www sin esquema", raw: "www.polerasnunoa.cl", want: "polerasnunoa.cl"},
		{name: "localhost", raw: "localhost", want: "localhost"},
		{name: "127.0.0.1", raw: "127.0.0.1", want: "127.0.0.1"},
		{name: "Tienda.CL", raw: "Tienda.CL", want: "tienda.cl"},
		{name: "a.b.c.cl", raw: "a.b.c.cl", want: "a.b.c.cl"},
		{name: "host de 253 caracteres", raw: long253, want: long253},
		{name: "host de 254 caracteres", raw: long254, wantErr: true},
		{name: "Entrada que no es un dominio: texto", raw: "no es un dominio", wantErr: true},
		{name: "Entrada que no es un dominio: http://", raw: "http://", wantErr: true},
		{name: "Entrada que no es un dominio: vacío", raw: "", wantErr: true},
		{name: "Entrada que no es un dominio: espacios", raw: "   ", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := store.NormalizeHost(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("NormalizeHost(%q) = %q, quiero ErrInvalidHost", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeHost(%q): %v", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeHost(%q) = %q, quiero %q", tc.raw, got, tc.want)
			}
		})
	}
}
