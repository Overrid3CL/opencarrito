package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/logx"
	"github.com/Overrid3CL/opencarrito/internal/platform/seed"
)

func main() {
	reset := flag.Bool("reset", false, "borra datos demo y vuelve a sembrar; no elimina usuarios")
	wipeAll := flag.Bool("wipe-all", false, "DESTRUCTIVO: elimina TODOS los tenants y usuarios y deja solo la organización demo")
	yes := flag.Bool("yes", false, "omite la confirmación interactiva de --wipe-all (para scripts/CI)")
	yesProd := flag.Bool("yes-prod", false, "PELIGROSO: permite ejecutar el seed demo con APP_ENV=production (crea admin con contraseña conocida)")
	industryCode := flag.String("industry", industry.Default, "rubro de la organización demo: "+strings.Join(industry.Codes(), ", "))
	flag.Parse()

	cfg := config.Load()
	logx.Setup(cfg)

	if *wipeAll {
		if cfg.IsProduction() {
			slog.Error("seed-tenant-demo --wipe-all está deshabilitado en producción (APP_ENV=production)")
			os.Exit(1)
		}
		if !*yes && !confirmWipe() {
			slog.Error("operación cancelada")
			os.Exit(1)
		}
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	res, err := seed.Run(context.Background(), db, seed.Options{Reset: *reset, WipeAll: *wipeAll, AllowProduction: *yesProd, IndustryCode: *industryCode, Config: cfg})
	if err != nil {
		slog.Error("seed-tenant-demo", "err", err)
		os.Exit(1)
	}

	slog.Info("seed-tenant-demo completed",
		"usuario", res.UserEmail,
		"org", res.OrgName,
		"slug", res.OrgSlug,
		"industria", res.IndustryCode,
		"modulos", strings.Join(res.EnabledModules, ", "),
	)
}

// confirmWipe pide confirmación explícita antes de un wipe destructivo.
func confirmWipe() bool {
	fmt.Print("ADVERTENCIA: esto eliminará TODOS los tenants y usuarios, dejando solo el demo.\nEscribe 'wipe' para continuar: ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	return strings.TrimSpace(line) == "wipe"
}
