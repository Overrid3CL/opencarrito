package jobs

import (
	"context"
	"database/sql"
	"fmt"
)

// deleteBatchSize bounds each DELETE so that a large backlog does not hold long
// locks or bloat WAL in a single statement.
const deleteBatchSize = 5000

// DeleteBatched deletes rows of table matching where (with $1..$n bound to
// args) in batches and returns the total deleted. The table must have an "id"
// primary key. table and where MUST be compile-time constants, never user input.
//
// Callers pass date cutoffs as time.Time parameters (UTC); the date columns are
// TIMESTAMPTZ, so comparisons are chronological, never textual.
func DeleteBatched(ctx context.Context, db *sql.DB, table, where string, args ...any) (int64, error) {
	q := fmt.Sprintf(
		`DELETE FROM %[1]s WHERE id IN (SELECT id FROM %[1]s WHERE %[2]s LIMIT %[3]d)`,
		table, where, deleteBatchSize)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		res, err := db.ExecContext(ctx, q, args...)
		if err != nil {
			return total, fmt.Errorf("delete from %s: %w", table, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
		if n < deleteBatchSize {
			return total, nil
		}
	}
}
