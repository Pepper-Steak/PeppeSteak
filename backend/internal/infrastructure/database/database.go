// Package database は管理用 SQLite を開き、バージョン付き SQL マイグレーションを適用する（ADR 2026-12-11、D-36）。
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	// Go だけで動く "sqlite" ドライバーを登録するため、cgo は不要。
	_ "modernc.org/sqlite"
)

const (
	sqliteDirectoryPermissions = fs.FileMode(0o700)
	sqliteFilePermissions      = fs.FileMode(0o600)
	migrationFailureTimeout    = 2 * time.Second
)

var (
	errSQLiteDirectoryPermissions = errors.New("sqlite directory must have permissions 0700")
	errPreviouslyFailedMigration  = errors.New(
		"migration previously failed; restore the pre-migration backup",
	)
	errUnknownMigrationScope   = errors.New("database has an unknown migration scope")
	errUnknownMigration        = errors.New("database has an unknown migration")
	errNoMigrationScopes       = errors.New("no migration scopes configured")
	errInvalidMigration        = errors.New("migration scope and files are required")
	errDuplicateMigrationScope = errors.New("duplicate migration scope")
)

// Open は path の SQLite ファイルを開く。なければ作成する。":memory:" は使い捨てのテストだけに使う。
//
// SQLite は同時に1つしか書き込めないため、接続プールを1本にし、
// トランザクションを短く保つ（D-36）。busy_timeout により、他のプロセスは
// すぐ失敗せずに書き込み可能になるまで待つ。
func Open(ctx context.Context, path string) (*sql.DB, error) {
	databaseURI := "file::memory:?"

	if path != ":memory:" {
		fileURI, err := sqliteFileURI(path)
		if err != nil {
			return nil, fmt.Errorf("prepare sqlite file %q: %w", path, err)
		}

		databaseURI = fileURI + "?"
	}

	query := url.Values{}
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_time_format", "sqlite")

	db, err := sql.Open("sqlite", databaseURI+query.Encode())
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

func sqliteFileURI(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve sqlite path %q: %w", path, err)
	}

	directory := filepath.Dir(absolutePath)

	err = secureSQLiteDirectory(directory)
	if err != nil {
		return "", err
	}

	err = secureSQLiteFile(absolutePath)
	if err != nil {
		return "", err
	}

	databaseURL := new(url.URL)
	databaseURL.Scheme = "file"
	databaseURL.Path = sqliteFileURIPath(absolutePath)

	return databaseURL.String(), nil
}

func secureSQLiteDirectory(directory string) error {
	err := os.MkdirAll(directory, sqliteDirectoryPermissions)
	if err != nil {
		return fmt.Errorf("create sqlite directory %q: %w", directory, err)
	}

	if runtime.GOOS == "windows" {
		return nil
	}

	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("inspect sqlite directory %q: %w", directory, err)
	}

	if info.Mode().Perm()&0o077 == 0 {
		return nil
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("inspect sqlite directory contents %q: %w", directory, err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("sqlite directory %q: %w", directory, errSQLiteDirectoryPermissions)
	}

	err = os.Chmod(directory, sqliteDirectoryPermissions)
	if err != nil {
		return fmt.Errorf("secure sqlite directory %q: %w", directory, err)
	}

	return nil
}

func secureSQLiteFile(path string) error {
	// This is a local database path from startup configuration, not a request path.
	databaseFile, err := os.OpenFile(
		filepath.Clean(path),
		os.O_CREATE|os.O_RDWR,
		sqliteFilePermissions,
	)
	if err != nil {
		return fmt.Errorf("create sqlite file %q: %w", path, err)
	}

	modeErr := databaseFile.Chmod(sqliteFilePermissions)
	closeErr := databaseFile.Close()

	if modeErr != nil {
		modeErr = fmt.Errorf("secure sqlite file %q: %w", path, modeErr)
	}

	fileErr := errors.Join(modeErr, closeErr)
	if fileErr != nil {
		return fileErr
	}

	return nil
}

func sqliteFileURIPath(absolutePath string) string {
	uriPath := filepath.ToSlash(absolutePath)
	if !strings.HasPrefix(uriPath, "/") {
		return "/" + uriPath
	}

	return uriPath
}
