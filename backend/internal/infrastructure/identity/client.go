package identity

import (
	"database/sql"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/Pepper-Steak/PeppeSteak/backend/internal/infrastructure/identity/ent"
)

// NewClient は開いている SQLite データベースから Ent クライアントを作る。
func NewClient(db *sql.DB) *ent.Client {
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
}
