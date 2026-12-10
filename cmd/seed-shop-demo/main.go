package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/logx"
	"github.com/Overrid3CL/opencarrito/internal/platform/seed/shopdemo"
)

func main() {
	envFile := flag.String("env-file", "examples/astro-basic/.env", "ruta del archivo .env a escribir")
	apiURL := flag.String("api-url", "http://localhost:8080", "URL del servidor para OPENCARRITO_API_URL")
	flag.Parse()

	cfg := config.Load()
	logx.Setup(cfg)

	db, err := database.Open(cfg.Database)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	res, err := shopdemo.RunWithOptions(context.Background(), db, cfg, shopdemo.Options{
		EnvFile: *envFile,
		APIURL:  *apiURL,
	})
	if err != nil {
		slog.Error("seed-shop-demo", "err", err)
		os.Exit(1)
	}

	slog.Info("seed-shop-demo completed",
		"usuario", res.UserEmail,
		"organizacion", res.OrgName,
		"org_id", res.OrgID,
		"env_file", *envFile,
	)
}
