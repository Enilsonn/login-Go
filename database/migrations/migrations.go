package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
)

var migrations embed.FS

func Up(ctx context.Context, db *sql.DB) error {
	tables, err := os.ReadDir("./tables")
	if err != nil {
		return fmt.Errorf("error to read migrations files")
	}

	for _, table := range tables {
		tableBytes, err := migrations.ReadFile(fmt.Sprintf("./tables/%s", table.Name()))
		if err != nil {
			return fmt.Errorf("error to read migration file %s", table.Name())
		}
		if _, err = db.ExecContext(ctx, string(tableBytes)); err != nil {
			return fmt.Errorf("error to exec migration %s", table.Name())
		}
	}
	return nil
}
