package config

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

func TestStorageConfig_validateDevelopmentAllowsLocal(t *testing.T) {
	cfg := StorageConfig{Driver: storage.DriverLocal}
	if err := cfg.validate("development"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStorageConfig_validateStagingRequiresR2(t *testing.T) {
	cfg := StorageConfig{Driver: storage.DriverLocal}
	if err := cfg.validate("staging"); err == nil {
		t.Fatal("expected error for local driver in staging")
	}
}

func TestStorageConfig_validateR2MissingCredentials(t *testing.T) {
	cfg := StorageConfig{Driver: storage.DriverR2, R2Bucket: "opencarrito"}
	if err := cfg.validate("production"); err == nil {
		t.Fatal("expected error for incomplete r2 config")
	}
}

func TestStorageConfig_validateR2Complete(t *testing.T) {
	cfg := StorageConfig{
		Driver:      storage.DriverR2,
		R2AccountID: "acc",
		R2AccessKey: "key",
		R2SecretKey: "secret",
		R2Bucket:    "opencarrito",
		R2KeyPrefix: "prod/",
	}
	if err := cfg.validate("production"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
