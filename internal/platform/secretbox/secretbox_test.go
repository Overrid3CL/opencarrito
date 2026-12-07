package secretbox

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestKeyFromBase64(t *testing.T) {
	t.Run("32 bytes", func(t *testing.T) {
		key := make([]byte, 32)
		for i := range key {
			key[i] = byte(i)
		}
		encoded := base64.StdEncoding.EncodeToString(key)
		
		decoded, err := KeyFromBase64(encoded)
		if err != nil {
			t.Fatalf("KeyFromBase64() error = %v", err)
		}
		if !bytes.Equal(decoded, key) {
			t.Error("KeyFromBase64() returned wrong key")
		}
	})
	
	t.Run("16 bytes", func(t *testing.T) {
		key := make([]byte, 16)
		encoded := base64.StdEncoding.EncodeToString(key)
		
		_, err := KeyFromBase64(encoded)
		if err == nil {
			t.Error("KeyFromBase64() should reject 16 byte key")
		}
	})
	
	t.Run("invalid base64", func(t *testing.T) {
		_, err := KeyFromBase64("not-valid-base64!!!")
		if err == nil {
			t.Error("KeyFromBase64() should reject invalid base64")
		}
	})
}

func TestBox_NoKey(t *testing.T) {
	box, err := New(nil)
	if err != nil {
		t.Fatalf("New(nil) error = %v", err)
	}
	
	_, err = box.Seal([]byte("test"), "context")
	if err != ErrNoKey {
		t.Errorf("Seal() with no key error = %v, want ErrNoKey", err)
	}
	
	_, err = box.Open([]byte{1, 2, 3}, "context")
	if err != ErrNoKey {
		t.Errorf("Open() with no key error = %v, want ErrNoKey", err)
	}
}

func TestBox_RoundTrip(t *testing.T) {
	key := make([]byte, 32)
	box, err := New(key)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	
	plaintext := []byte("secreto")
	context := "org-1:flow:live"
	
	sealed, err := box.Seal(plaintext, context)
	if err != nil {
		t.Fatalf("Seal() error = %v", err)
	}
	
	decrypted, err := box.Open(sealed, context)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Open() = %q, want %q", decrypted, plaintext)
	}
}

func TestBox_WrongContext(t *testing.T) {
	key := make([]byte, 32)
	box, err := New(key)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	
	plaintext := []byte("secreto")
	sealed, err := box.Seal(plaintext, "org-1:flow:live")
	if err != nil {
		t.Fatalf("Seal() error = %v", err)
	}
	
	_, err = box.Open(sealed, "org-2:flow:live")
	if err == nil {
		t.Error("Open() with wrong context should fail")
	}
	if err != ErrDecrypt {
		t.Errorf("Open() with wrong context error = %v, want ErrDecrypt", err)
	}
}

func TestBox_AlteredCiphertext(t *testing.T) {
	key := make([]byte, 32)
	box, err := New(key)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	
	plaintext := []byte("secreto")
	sealed, err := box.Seal(plaintext, "context")
	if err != nil {
		t.Fatalf("Seal() error = %v", err)
	}
	
	sealed[len(sealed)-1] ^= 1
	
	_, err = box.Open(sealed, "context")
	if err == nil {
		t.Error("Open() with altered ciphertext should fail")
	}
	if err != ErrDecrypt {
		t.Errorf("Open() with altered ciphertext error = %v, want ErrDecrypt", err)
	}
}

func TestBox_TwoSealsDiffer(t *testing.T) {
	key := make([]byte, 32)
	box, err := New(key)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	
	plaintext := []byte("secreto")
	context := "context"
	
	sealed1, err := box.Seal(plaintext, context)
	if err != nil {
		t.Fatalf("Seal() error = %v", err)
	}
	
	sealed2, err := box.Seal(plaintext, context)
	if err != nil {
		t.Fatalf("Seal() error = %v", err)
	}
	
	if bytes.Equal(sealed1, sealed2) {
		t.Error("Two Seal() calls with same input produced identical output")
	}
}

func TestBox_UnsupportedVersion(t *testing.T) {
	key := make([]byte, 32)
	box, err := New(key)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	
	sealed := []byte{2, 1, 2, 3, 4, 5}
	
	_, err = box.Open(sealed, "context")
	if err != ErrUnsupportedVersion {
		t.Errorf("Open() with version 2 error = %v, want ErrUnsupportedVersion", err)
	}
}
