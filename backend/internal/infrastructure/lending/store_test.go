package lending_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	app "github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/application/lending/lendingtest"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/database"
	infra "github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/lending"
)

func TestStoreContract(t *testing.T) {
	t.Parallel()

	lendingtest.RunStoreContract(t, func(t *testing.T) app.Store {
		t.Helper()

		return infra.NewStore(openDatabase(t))
	})
}

// openDatabase は本番と同じ手順でマイグレーション済みの SQLite ファイルを開く。
func openDatabase(t *testing.T) *sql.DB {
	t.Helper()

	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "lending.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	migrations, err := infra.Migrations()
	if err != nil {
		t.Fatal(err)
	}

	err = database.MigrateAll(
		t.Context(),
		db,
		database.Migration{Scope: infra.MigrationScope, Files: migrations},
	)
	if err != nil {
		t.Fatal(err)
	}

	return db
}
