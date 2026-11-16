package identity

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrationScope はこのコンテキストのマイグレーションを記録する際の名前である。
const MigrationScope = "identity"

// Migrations は identity のテーブル用のバージョン付き SQL ファイルを返す。
// ファイルは Ent スキーマから生成し、Git の差分で確認する（D-34）。
func Migrations() (fs.FS, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open embedded migrations: %w", err)
	}

	return files, nil
}
