// Command platform-admin grants, revokes and lists the GLOBAL platform role
// (users.role = 'admin') that gives access to the /admin operator panel.
// It is the only supported way to create a platform operator in production.
//
//	go run ./cmd/platform-admin grant  --email=ops@example.com [--yes]
//	go run ./cmd/platform-admin revoke --email=ops@example.com [--yes]
//	go run ./cmd/platform-admin list
//
// Role changes can take up to 5 minutes to reach the (cached) user resolver of a
// running API; /admin itself re-checks the database on every request.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/onboard"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	email := fs.String("email", "", "correo del usuario")
	yes := fs.Bool("yes", false, "confirmar ejecución en APP_ENV=production")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}

	var role string
	switch cmd {
	case "grant":
		role = authctx.RoleAdmin
	case "revoke":
		role = authctx.RoleUser
	case "list":
	default:
		usage()
		os.Exit(2)
	}

	cfg := config.Load()
	if cmd != "list" {
		if *email == "" {
			log.Fatal("--email es obligatorio")
		}
		if cfg.IsProduction() && !*yes {
			log.Fatal("en producción usa --yes para confirmar el cambio de rol de plataforma")
		}
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()
	ctx := context.Background()

	if cmd == "list" {
		emails, err := onboard.ListPlatformAdmins(ctx, db)
		if err != nil {
			log.Fatal(err)
		}
		if len(emails) == 0 {
			fmt.Println("no hay administradores de plataforma")
		}
		for _, e := range emails {
			fmt.Println(e)
		}
		return
	}

	id, err := onboard.SetPlatformRole(ctx, db, *email, role)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("rol de plataforma de %s (id=%s) = %s", *email, id, role)
}

func usage() {
	fmt.Fprint(os.Stderr, `Uso:
  go run ./cmd/platform-admin grant  --email=ops@example.com [--yes]
  go run ./cmd/platform-admin revoke --email=ops@example.com [--yes]
  go run ./cmd/platform-admin list

grant/revoke cambian users.role (rol de plataforma, NO el rol dentro de una organización).
En APP_ENV=production se exige --yes.
`)
}
