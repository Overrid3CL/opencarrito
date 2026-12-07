package database

import (
	"database/sql"
	"testing"
	"time"
)

// tsTable creates a throwaway table with TEXT date columns, as older databases had.
func tsTable(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	_, _ = db.Exec(`DROP TABLE IF EXISTS ` + name)
	t.Cleanup(func() { _, _ = db.Exec(`DROP TABLE IF EXISTS ` + name) })
	if _, err := db.Exec(`CREATE TABLE ` + name + ` (
		id TEXT PRIMARY KEY,
		created_at TEXT NOT NULL,
		seen_at TEXT,
		day TEXT NOT NULL DEFAULT ''
	)`); err != nil {
		t.Fatal(err)
	}
}

func convert(t *testing.T, db *sql.DB, fn func(ExecQuerier) error) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestConvertTextColumnToTimestamptz_KeepsInstant(t *testing.T) {
	db := openTestDB(t)
	tsTable(t, db, "ts_convert_test")
	rows := []struct{ id, created, seen string }{
		{"utc", "2026-03-01T10:00:00Z", "2026-03-01T10:00:00Z"},
		{"offset", "2026-03-01T10:00:00-03:00", "2026-03-01T10:00:00+05:30"},
		{"naive", "2026-03-01 10:00:00", ""},
		{"null", "2026-03-01T00:00:00Z", ""},
	}
	for _, r := range rows {
		var seen any = r.seen
		if r.id == "null" {
			seen = nil
		}
		if _, err := db.Exec(`INSERT INTO ts_convert_test (id, created_at, seen_at) VALUES ($1,$2,$3)`, r.id, r.created, seen); err != nil {
			t.Fatal(err)
		}
	}

	convert(t, db, func(q ExecQuerier) error {
		return ConvertTextColumns(q, ConvertToTimestamptz, map[string][]string{"ts_convert_test": {"created_at", "seen_at"}})
	})

	for _, c := range []string{"created_at", "seen_at"} {
		dt, err := ColumnDataType(db, "ts_convert_test", c)
		if err != nil || dt != "timestamp with time zone" {
			t.Fatalf("%s type = %q err=%v", c, dt, err)
		}
	}
	want := map[string]time.Time{
		"utc":    time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC),
		"offset": time.Date(2026, 3, 1, 13, 0, 0, 0, time.UTC),
		"naive":  time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), // offset-less = UTC
	}
	for id, w := range want {
		var got time.Time
		if err := db.QueryRow(`SELECT created_at FROM ts_convert_test WHERE id=$1`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(w) {
			t.Errorf("%s created_at = %v, want %v", id, got.UTC(), w)
		}
	}
	// seen_at: +05:30 keeps its instant; '' and NULL both end up NULL.
	var seen sql.NullTime
	if err := db.QueryRow(`SELECT seen_at FROM ts_convert_test WHERE id='offset'`).Scan(&seen); err != nil {
		t.Fatal(err)
	}
	if !seen.Valid || !seen.Time.Equal(time.Date(2026, 3, 1, 4, 30, 0, 0, time.UTC)) {
		t.Errorf("offset seen_at = %v", seen)
	}
	for _, id := range []string{"naive", "null"} {
		if err := db.QueryRow(`SELECT seen_at FROM ts_convert_test WHERE id=$1`, id).Scan(&seen); err != nil {
			t.Fatal(err)
		}
		if seen.Valid {
			t.Errorf("%s seen_at should be NULL, got %v", id, seen.Time)
		}
	}
	// NOT NULL is preserved.
	if _, err := db.Exec(`INSERT INTO ts_convert_test (id, created_at) VALUES ('x', NULL)`); err == nil {
		t.Error("created_at lost its NOT NULL constraint")
	}
}

func TestConvertTextColumn_Idempotent(t *testing.T) {
	db := openTestDB(t)
	tsTable(t, db, "ts_idem_test")
	if _, err := db.Exec(`INSERT INTO ts_idem_test (id, created_at) VALUES ('a', '2026-03-01T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		convert(t, db, func(q ExecQuerier) error {
			return ConvertTextColumnToTimestamptz(q, "ts_idem_test", "created_at")
		})
	}
	var got time.Time
	if err := db.QueryRow(`SELECT created_at FROM ts_idem_test`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if !got.Equal(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("created_at = %v", got)
	}
	// A missing column is a no-op, not an error.
	convert(t, db, func(q ExecQuerier) error {
		return ConvertTextColumnToTimestamptz(q, "ts_idem_test", "does_not_exist")
	})
}

func TestConvertTextColumnToDate(t *testing.T) {
	db := openTestDB(t)
	tsTable(t, db, "ts_date_test")
	for id, d := range map[string]string{"a": "2026-03-05", "b": "", "c": "2026-03-06T23:00:00Z"} {
		if _, err := db.Exec(`INSERT INTO ts_date_test (id, created_at, day) VALUES ($1, '2026-01-01T00:00:00Z', $2)`, id, d); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`ALTER TABLE ts_date_test ALTER COLUMN day DROP NOT NULL`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		convert(t, db, func(q ExecQuerier) error { return ConvertTextColumnToDate(q, "ts_date_test", "day") })
	}
	if dt, _ := ColumnDataType(db, "ts_date_test", "day"); dt != "date" {
		t.Fatalf("day type = %q", dt)
	}
	check := func(id string, valid bool, want string) {
		var d sql.NullTime
		if err := db.QueryRow(`SELECT day FROM ts_date_test WHERE id=$1`, id).Scan(&d); err != nil {
			t.Fatal(err)
		}
		if d.Valid != valid || (valid && d.Time.Format("2006-01-02") != want) {
			t.Errorf("%s day = %v (valid=%v), want %q valid=%v", id, d.Time, d.Valid, want, valid)
		}
	}
	check("a", true, "2026-03-05")
	check("b", false, "")
	check("c", true, "2026-03-06")
}

func TestEnsureSchemaMigrations_AppliedAtIsTimestamptz(t *testing.T) {
	db := openTestDB(t)
	// Fresh/current databases already have TIMESTAMPTZ; the conversion is a no-op.
	if err := ensureSchemaMigrations(db); err != nil {
		t.Fatal(err)
	}
	dt, err := ColumnDataType(db, "schema_migrations", "applied_at")
	if err != nil || dt != "timestamp with time zone" {
		t.Fatalf("applied_at type = %q err=%v", dt, err)
	}
}

// HasColumn y ColumnDataType solo deben mirar el esquema actual: una tabla con el
// mismo nombre en otro esquema no cuenta.
func TestHasColumn_OnlyCurrentSchema(t *testing.T) {
	db := openTestDB(t)
	const schema, table = "hc_other_schema", "hc_probe_table"
	_, _ = db.Exec(`DROP SCHEMA IF EXISTS ` + schema + ` CASCADE`)
	_, _ = db.Exec(`DROP TABLE IF EXISTS ` + table)
	t.Cleanup(func() {
		_, _ = db.Exec(`DROP SCHEMA IF EXISTS ` + schema + ` CASCADE`)
		_, _ = db.Exec(`DROP TABLE IF EXISTS ` + table)
	})
	if _, err := db.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE ` + schema + `.` + table + ` (probe_col TEXT)`); err != nil {
		t.Fatal(err)
	}

	if ok, err := HasColumn(db, table, "probe_col"); err != nil || ok {
		t.Fatalf("HasColumn must ignore other schemas: ok=%v err=%v", ok, err)
	}
	if dt, err := ColumnDataType(db, table, "probe_col"); err != nil || dt != "" {
		t.Fatalf("ColumnDataType must ignore other schemas: dt=%q err=%v", dt, err)
	}

	if _, err := db.Exec(`CREATE TABLE ` + table + ` (probe_col TIMESTAMPTZ)`); err != nil {
		t.Fatal(err)
	}
	if ok, err := HasColumn(db, table, "probe_col"); err != nil || !ok {
		t.Fatalf("HasColumn in current schema: ok=%v err=%v", ok, err)
	}
	if dt, err := ColumnDataType(db, table, "probe_col"); err != nil || dt != "timestamp with time zone" {
		t.Fatalf("ColumnDataType in current schema: dt=%q err=%v", dt, err)
	}
}
