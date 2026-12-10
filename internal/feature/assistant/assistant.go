// Package assistant keeps ONLY the database migrations of the sample "assistant"
// feature that came with the base. The feature itself was removed in
// f1a-11-retirar-ejemplos; the migrations stay because later migrations depend
// on these tables and applied migrations are never edited.
package assistant

import (
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/215_assistant_usages.sql
var migration215 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "215", Name: "assistant_usages", SQL: migration215},
	}
}
