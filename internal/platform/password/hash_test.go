package password

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHash_UsaCostoConfigurado(t *testing.T) {
	h, err := Hash("secreto-largo-123")
	if err != nil {
		t.Fatal(err)
	}
	cost, err := bcrypt.Cost([]byte(h))
	if err != nil {
		t.Fatal(err)
	}
	if cost != Cost {
		t.Fatalf("costo: got %d want %d", cost, Cost)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(h), []byte("secreto-largo-123")); err != nil {
		t.Fatalf("el hash debe verificar: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(h), []byte("otra")); err == nil {
		t.Fatal("una contraseña distinta no debe verificar")
	}
}

func TestCost_NoMenorQue12(t *testing.T) {
	if Cost < 12 {
		t.Fatalf("Cost=%d, el mínimo recomendado es 12", Cost)
	}
}
