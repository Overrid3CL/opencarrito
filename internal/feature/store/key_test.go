package store_test

import (
	"regexp"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
)

func TestClavesGeneradas_Formato(t *testing.T) {
	testKey, err := store.GenerateKey(false)
	if err != nil {
		t.Fatal(err)
	}
	liveKey, err := store.GenerateKey(true)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^pk_test_[A-Za-z0-9]{24}$`).MatchString(testKey) {
		t.Fatalf("clave de prueba %q no cumple ^pk_test_[A-Za-z0-9]{24}$", testKey)
	}
	if !regexp.MustCompile(`^pk_live_[A-Za-z0-9]{24}$`).MatchString(liveKey) {
		t.Fatalf("clave real %q no cumple ^pk_live_[A-Za-z0-9]{24}$", liveKey)
	}
	if !store.ValidKey(testKey) || !store.ValidKey(liveKey) {
		t.Fatal("ValidKey rechazó una clave recién generada")
	}
	for _, bad := range []string{"", "pk_test_noexiste", "sk_algo", "pk_live_corta", "pk_test_" + testKey[8:31]} {
		if store.ValidKey(bad) {
			t.Fatalf("ValidKey(%q) = true, quiero false", bad)
		}
	}
}

func TestMilClavesGeneradasSonDistintas(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	pattern := regexp.MustCompile(`^pk_test_[A-Za-z0-9]{24}$`)
	for i := 0; i < 1000; i++ {
		k, err := store.GenerateKey(false)
		if err != nil {
			t.Fatal(err)
		}
		if !pattern.MatchString(k) {
			t.Fatalf("clave %q no cumple el patrón", k)
		}
		if _, ok := seen[k]; ok {
			t.Fatalf("clave repetida en %d generaciones: %s", i, k)
		}
		seen[k] = struct{}{}
	}
}
