package storage

import (
	"context"
	"fmt"
	"strings"
)

// Driver names for STORAGE_DRIVER.
const (
	DriverLocal = "local"
	DriverR2    = "r2"
)

// Config selects the blob storage backend.
type Config struct {
	Driver       string
	LocalBaseDir string
	R2           R2Config
}

// New builds a BlobStore from configuration.
func New(ctx context.Context, cfg Config) (BlobStore, error) {
	driver := strings.TrimSpace(cfg.Driver)
	switch driver {
	case DriverLocal, "":
		return NewLocalStore(cfg.LocalBaseDir), nil
	case DriverR2:
		return NewR2Store(ctx, cfg.R2)
	default:
		return nil, fmt.Errorf("unknown storage driver %q", driver)
	}
}
