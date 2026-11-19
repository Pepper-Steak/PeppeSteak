// Package lending は貸出・操作受付を管理用 SQLite に保存する。
package lending

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrationScope はこのコンテキストのマイグレーションを記録する際の名前である。
const MigrationScope = "lending"

// Migrations は貸出テーブル用のバージョン付き SQL を返す。
func Migrations() (fs.FS, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open embedded lending migrations: %w", err)
	}

	return files, nil
}
