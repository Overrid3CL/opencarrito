package config

import "testing"

func TestLoad_WebhookAllowPrivateHosts(t *testing.T) {
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_HOSTS", "")
	if Load().WebhookAllowPrivateHosts {
		t.Fatal("por defecto debe ser false")
	}
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_HOSTS", "true")
	if !Load().WebhookAllowPrivateHosts {
		t.Fatal("true debe habilitar destinos privados")
	}
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_HOSTS", "false")
	if Load().WebhookAllowPrivateHosts {
		t.Fatal("false debe dejarlo deshabilitado")
	}
}
