package db

import (
	"database/sql"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil/dbenv"
)

// Open abre la base de tests. Fija DB_DATABASE=opencarrito_test cuando el entorno no
// la trae (ver dbenv.Default), para no escribir en la base de desarrollo.
func Open(t *testing.T) *sql.DB {
	t.Helper()
	dbenv.Default()
	cfg := config.Load()
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func Migrate(t *testing.T, db *sql.DB, migrations []database.Migration) {
	t.Helper()
	if err := database.RunMigrations(db, migrations); err != nil {
		t.Fatal(err)
	}
}
