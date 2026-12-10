// Package compute は VM の台帳を管理用 SQLite に保存する。
package compute

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// MigrationScope はこのコンテキストのマイグレーションを記録する際の名前である。
const MigrationScope = "compute"

// Migrations は VM 台帳テーブル用のバージョン付き SQL を返す。
func Migrations() (fs.FS, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open embedded compute migrations: %w", err)
	}

	return files, nil
}
