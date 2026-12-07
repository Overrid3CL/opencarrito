package database

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
)

// ExecQuerier is satisfied by *sql.DB and *sql.Tx.
type ExecQuerier interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

// HasColumn reports whether table has column (PostgreSQL information_schema).
func HasColumn(q ExecQuerier, table, column string) (bool, error) {
	var n int
	err := q.QueryRow(
		`SELECT COUNT(1) FROM information_schema.columns
		 WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`,
		table, column,
	).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("information_schema %s.%s: %w", table, column, err)
	}
	return n > 0, nil
}

// AddColumnIfNotExists runs ALTER TABLE ... ADD COLUMN only when the column is missing.
// columnDef is the SQL fragment after the column name (e.g. "TEXT", "TEXT NOT NULL DEFAULT 'user'").
func AddColumnIfNotExists(q ExecQuerier, table, column, columnDef string) error {
	exists, err := HasColumn(q, table, column)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = q.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, columnDef))
	return err
}

// ColumnDataType returns the information_schema data_type of table.column
// (e.g. "text", "timestamp with time zone", "date"), or "" when the column does
// not exist.
func ColumnDataType(q ExecQuerier, table, column string) (string, error) {
	var dt string
	err := q.QueryRow(
		`SELECT data_type FROM information_schema.columns
		 WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`,
		table, column,
	).Scan(&dt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("information_schema %s.%s: %w", table, column, err)
	}
	return dt, nil
}

// ConvertTextColumnToTimestamptz converts table.column to TIMESTAMPTZ only when it is
// still TEXT (idempotent: a column that is already TIMESTAMPTZ, or missing, is left
// alone). Existing values keep their instant: RFC3339 strings with an offset are
// parsed exactly, offset-less strings are read as UTC, and empty strings become NULL.
// Any column DEFAULT is dropped (a text default such as '' is not a valid timestamp);
// NOT NULL, indexes and partial-index predicates are preserved by PostgreSQL.
// Must run inside the migration transaction so the SET LOCAL applies.
func ConvertTextColumnToTimestamptz(q ExecQuerier, table, column string) error {
	return convertTextColumn(q, table, column, "TIMESTAMPTZ", "::timestamptz")
}

// ConvertTextColumnToDate is the DATE twin of ConvertTextColumnToTimestamptz, for
// columns that semantically hold a calendar day (YYYY-MM-DD). Values with a time
// part keep only their date.
func ConvertTextColumnToDate(q ExecQuerier, table, column string) error {
	return convertTextColumn(q, table, column, "DATE", "::date")
}

func convertTextColumn(q ExecQuerier, table, column, newType, cast string) error {
	dt, err := ColumnDataType(q, table, column)
	if err != nil {
		return err
	}
	if dt != "text" {
		return nil
	}
	if _, err := q.Exec(`SET LOCAL TimeZone = 'UTC'`); err != nil {
		return fmt.Errorf("set timezone: %w", err)
	}
	if _, err := q.Exec(fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT`, table, column)); err != nil {
		return fmt.Errorf("drop default %s.%s: %w", table, column, err)
	}
	stmt := fmt.Sprintf(
		`ALTER TABLE %[1]s ALTER COLUMN %[2]s TYPE %[3]s USING NULLIF(%[2]s, '')%[4]s`,
		table, column, newType, cast,
	)
	if _, err := q.Exec(stmt); err != nil {
		return fmt.Errorf("convert %s.%s to %s: %w", table, column, newType, err)
	}
	return nil
}

// ColumnKind selects the target type of ConvertTextColumns.
type ColumnKind int

const (
	ConvertToTimestamptz ColumnKind = iota
	ConvertToDate
)

// ConvertTextColumns applies ConvertTextColumnToTimestamptz or ConvertTextColumnToDate
// (per kind) to every table.column in columns, in a deterministic order.
func ConvertTextColumns(q ExecQuerier, kind ColumnKind, columns map[string][]string) error {
	tables := make([]string, 0, len(columns))
	for t := range columns {
		tables = append(tables, t)
	}
	sort.Strings(tables)
	for _, t := range tables {
		for _, c := range columns[t] {
			var err error
			if kind == ConvertToDate {
				err = ConvertTextColumnToDate(q, t, c)
			} else {
				err = ConvertTextColumnToTimestamptz(q, t, c)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}
