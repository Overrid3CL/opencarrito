package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

// StorageConfig groups blob storage settings (local dev vs Cloudflare R2).
type StorageConfig struct {
	Driver       string
	LocalBaseDir string
	R2AccountID  string
	R2AccessKey  string
	R2SecretKey  string
	R2Bucket     string
	R2Endpoint   string
	R2KeyPrefix  string
}

func loadStorageConfig(appEnv string) StorageConfig {
	driver := strings.TrimSpace(os.Getenv("STORAGE_DRIVER"))
	if driver == "" {
		if appEnv == "development" {
			driver = storage.DriverLocal
		} else {
			driver = storage.DriverR2
		}
	}
	return StorageConfig{
		Driver:       driver,
		LocalBaseDir: envOr("STORAGE_LOCAL_BASE_DIR", "data/uploads"),
		R2AccountID:  os.Getenv("STORAGE_R2_ACCOUNT_ID"),
		R2AccessKey:  os.Getenv("STORAGE_R2_ACCESS_KEY_ID"),
		R2SecretKey:  os.Getenv("STORAGE_R2_SECRET_ACCESS_KEY"),
		R2Bucket:     os.Getenv("STORAGE_R2_BUCKET"),
		R2Endpoint:   os.Getenv("STORAGE_R2_ENDPOINT"),
		R2KeyPrefix:  os.Getenv("STORAGE_R2_KEY_PREFIX"),
	}
}

// RequiresObjectStorage is true for any deployed environment (not local dev).
func (c Config) RequiresObjectStorage() bool {
	return c.AppEnv != "development"
}

// StoragePlatformConfig maps env config to the storage package.
func (c StorageConfig) StoragePlatformConfig() storage.Config {
	return storage.Config{
		Driver:       c.Driver,
		LocalBaseDir: c.LocalBaseDir,
		R2: storage.R2Config{
			AccountID:       c.R2AccountID,
			AccessKeyID:     c.R2AccessKey,
			SecretAccessKey: c.R2SecretKey,
			Bucket:          c.R2Bucket,
			Endpoint:        c.R2Endpoint,
			KeyPrefix:       c.R2KeyPrefix,
		},
	}
}

func (c StorageConfig) validate(appEnv string) error {
	requiresR2 := appEnv != "development"
	driver := strings.TrimSpace(c.Driver)
	if driver == "" {
		if requiresR2 {
			driver = storage.DriverR2
		} else {
			driver = storage.DriverLocal
		}
	}
	if requiresR2 && driver != storage.DriverR2 {
		return fmt.Errorf("STORAGE_DRIVER must be %q when APP_ENV is not development", storage.DriverR2)
	}
	if driver == storage.DriverR2 {
		if c.R2AccessKey == "" || c.R2SecretKey == "" {
			return fmt.Errorf("STORAGE_R2_ACCESS_KEY_ID and STORAGE_R2_SECRET_ACCESS_KEY are required when STORAGE_DRIVER=r2")
		}
		if c.R2Bucket == "" {
			return fmt.Errorf("STORAGE_R2_BUCKET is required when STORAGE_DRIVER=r2")
		}
		if c.R2AccountID == "" && c.R2Endpoint == "" {
			return fmt.Errorf("STORAGE_R2_ACCOUNT_ID or STORAGE_R2_ENDPOINT is required when STORAGE_DRIVER=r2")
		}
	}
	return nil
}
