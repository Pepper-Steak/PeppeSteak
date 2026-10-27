// Package database は管理用 SQLite を開き、バージョン付き SQL マイグレーションを適用する（D-34、D-36）。
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"

	// Go だけで動く "sqlite" ドライバーを登録するため、cgo は不要。
	_ "modernc.org/sqlite"
)

// Open は path の SQLite ファイルを開く。なければ作成する。":memory:" は使い捨てのテストだけに使う。
//
// SQLite は同時に1つしか書き込めないため、接続プールを1本にし、
// トランザクションを短く保つ（D-36）。busy_timeout により、他のプロセスは
// すぐ失敗せずに書き込み可能になるまで待つ。
func Open(ctx context.Context, path string) (*sql.DB, error) {
	query := url.Values{}
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "journal_mode(WAL)")

	db, err := sql.Open("sqlite", "file:"+path+"?"+query.Encode())
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}

	db.SetMaxOpenConns(1)

	err = db.PingContext(ctx)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("ping sqlite %q: %w", path, err), db.Close())
	}

	return db, nil
}

// Migrate は未適用の *.sql ファイルをファイル名順に適用する。
// scope はファイルを所有するコンテキストを表し、別のコンテキストで同じファイル名を使えるようにする。
// 適用済みのファイルは編集せず、スキーマ変更ごとに新しい番号付きファイルを追加する。
func Migrate(ctx context.Context, db *sql.DB, scope string, migrations fs.FS) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		scope TEXT NOT NULL,
		name TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (scope, name)
	)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}

	slices.Sort(names)

	for _, name := range names {
		err := applyOne(ctx, db, scope, migrations, name)
		if err != nil {
			return err
		}
	}

	return nil
}

func applyOne(ctx context.Context, db *sql.DB, scope string, migrations fs.FS, name string) error {
	script, err := fs.ReadFile(migrations, name)
	if err != nil {
		return fmt.Errorf("read migration %s/%s: %w", scope, name, err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s/%s: %w", scope, name, err)
	}

	err = applyInTx(ctx, tx, scope, name, string(script))
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit migration %s/%s: %w", scope, name, err)
	}

	return nil
}

// applyInTx は未記録のマイグレーションを1つ適用し、その結果を記録する。
func applyInTx(ctx context.Context, tx *sql.Tx, scope, name, script string) error {
	var applied int

	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE scope = ? AND name = ?`, scope, name).
		Scan(&applied)
	if err != nil {
		return fmt.Errorf("check migration %s/%s: %w", scope, name, err)
	}

	if applied > 0 {
		return nil
	}

	if strings.TrimSpace(script) != "" {
		_, err = tx.ExecContext(ctx, script)
		if err != nil {
			return fmt.Errorf("apply migration %s/%s: %w", scope, name, err)
		}
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO schema_migrations (scope, name) VALUES (?, ?)`,
		scope,
		name,
	)
	if err != nil {
		return fmt.Errorf("record migration %s/%s: %w", scope, name, err)
	}

	return nil
}
