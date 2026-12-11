package webhook_test

import (
	"net"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

func TestDialControl_TablaDeRangos(t *testing.T) {
	cases := []struct {
		name    string
		ip      string
		allowed bool
	}{
		{"privada 10", "10.0.0.1", false},
		{"privada 172", "172.16.5.1", false},
		{"privada 192", "192.168.1.1", false},
		{"loopback", "127.0.0.1", false},
		{"enlace local", "169.254.169.254", false},
		{"cgNAT", "100.64.0.1", false},
		{"ietf 192.0.0", "192.0.0.8", false},
		{"benchmark", "198.18.0.1", false},
		{"nat64", "64:ff9b::1", false},
		{"fc00", "fc00::1", false},
		{"fe80", "fe80::1", false},
		{"multicast", "224.0.0.1", false},
		{"unspecified", "0.0.0.0", false},
		{"ipv4 dentro de ipv6", "::ffff:127.0.0.1", false},
		{"ipv4 privada mapeada", "::ffff:10.0.0.1", false},
		{"publica v4", "93.184.216.34", true},
		{"publica v6", "2606:2800:220:1::1", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ip := net.ParseIP(tc.ip)
			if ip == nil {
				t.Fatalf("IP inválida %q", tc.ip)
			}
			got := webhook.IPAllowed(ip)
			if got != tc.allowed {
				t.Fatalf("IPAllowed(%s) = %v, want %v", tc.ip, got, tc.allowed)
			}
		})
	}
}

func TestValidateURL_DireccionSinHTTPSEnProduccion(t *testing.T) {
	if err := webhook.ValidateURL("http://mi-tienda.cl/hook", false); err == nil {
		t.Fatal("esperaba error sin https")
	}
}

func TestValidateURL_DireccionConCredenciales(t *testing.T) {
	if err := webhook.ValidateURL("https://usuario:clave@mi-tienda.cl/hook", false); err == nil {
		t.Fatal("esperaba error con credenciales")
	}
}

func TestValidateURL_DireccionValida(t *testing.T) {
	if err := webhook.ValidateURL("https://mi-tienda.cl/hooks/opencarrito", false); err != nil {
		t.Fatal(err)
	}
}

func TestValidateURL_HTTPCuandoSePermite(t *testing.T) {
	if err := webhook.ValidateURL("http://n8n:5678/webhook/pedidos", true); err != nil {
		t.Fatal(err)
	}
}
