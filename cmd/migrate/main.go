package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/logx"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		fmt.Println("config validation error:", err)
		os.Exit(1)
	}
	logx.Setup(cfg)

	db, err := database.Open(cfg.Database)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")
}
