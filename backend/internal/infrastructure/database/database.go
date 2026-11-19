// Package database は管理用 SQLite を開き、バージョン付き SQL マイグレーションを適用する（D-34、D-36）。
package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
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

	databaseURL := url.URL{
		Scheme:      "file",
		Opaque:      "",
		User:        nil,
		Host:        "",
		Path:        sqliteFileURIPath(absolutePath),
		RawPath:     "",
		OmitHost:    false,
		ForceQuery:  false,
		RawQuery:    "",
		Fragment:    "",
		RawFragment: "",
	}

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

// Migration identifies the schema files owned by one bounded context.
type Migration struct {
	Scope string
	Files fs.FS
}

// Migrate applies the pending SQL files for one migration scope.
func Migrate(ctx context.Context, db *sql.DB, scope string, migrations fs.FS) error {
	return MigrateAll(ctx, db, Migration{Scope: scope, Files: migrations})
}

// MigrateAll applies pending SQL files for every context wired by an entry point.
// Each file runs in its own transaction and is recorded with its owning scope.
func MigrateAll(ctx context.Context, db *sql.DB, migrations ...Migration) error {
	if len(migrations) == 0 {
		return errNoMigrationScopes
	}

	err := ensureMigrationTables(ctx, db)
	if err != nil {
		return err
	}

	knownScopes, err := migrationScopes(migrations)
	if err != nil {
		return err
	}

	err = rejectUnknownScopes(ctx, db, knownScopes)
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		err = migrateScope(ctx, db, migration)
		if err != nil {
			return err
		}
	}

	return nil
}

func migrationScopes(migrations []Migration) (map[string]struct{}, error) {
	knownScopes := make(map[string]struct{}, len(migrations))
	for _, migration := range migrations {
		if migration.Scope == "" || migration.Files == nil {
			return nil, errInvalidMigration
		}

		if _, exists := knownScopes[migration.Scope]; exists {
			return nil, fmt.Errorf("%w: %q", errDuplicateMigrationScope, migration.Scope)
		}

		knownScopes[migration.Scope] = struct{}{}
	}

	return knownScopes, nil
}

func migrateScope(ctx context.Context, db *sql.DB, migration Migration) error {
	pending, err := pendingMigrations(ctx, db, migration.Scope, migration.Files)
	if err != nil {
		return err
	}

	if len(pending) == 0 {
		return finishMigrationAttempt(ctx, db, migration.Scope)
	}

	_, err = beginMigrationAttempt(ctx, db, migration.Scope, pending[0])
	if err != nil {
		return err
	}

	for _, name := range pending {
		err = applyMarkedMigration(ctx, db, migration.Scope, migration.Files, name)
		if err != nil {
			return err
		}
	}

	return finishMigrationAttempt(ctx, db, migration.Scope)
}

func ensureMigrationTables(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		scope TEXT NOT NULL,
		name TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (scope, name)
	)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migration_failures (
		scope TEXT PRIMARY KEY,
		name TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create schema_migration_failures: %w", err)
	}

	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migration_attempts (
		scope TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		generation TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create schema_migration_attempts: %w", err)
	}

	return nil
}

func pendingMigrations(
	ctx context.Context,
	db *sql.DB,
	scope string,
	migrations fs.FS,
) ([]string, error) {
	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}

	slices.Sort(names)

	known := make(map[string]bool, len(names))
	for _, name := range names {
		known[name] = true
	}

	var failedName string

	err = db.QueryRowContext(ctx, `SELECT name FROM schema_migration_failures WHERE scope = ?`, scope).
		Scan(&failedName)
	if err == nil {
		return nil, fmt.Errorf(
			"migration %s/%s: %w",
			scope,
			failedName,
			errPreviouslyFailedMigration,
		)
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check failed migration for %s: %w", scope, err)
	}

	appliedNames, err := appliedMigrationNames(ctx, db, scope)
	if err != nil {
		return nil, err
	}

	applied := make(map[string]bool, len(names))

	for _, name := range appliedNames {
		if !known[name] {
			return nil, fmt.Errorf("migration %s/%s: %w", scope, name, errUnknownMigration)
		}

		applied[name] = true
	}

	var pending []string

	for _, name := range names {
		if !applied[name] {
			pending = append(pending, name)
		}
	}

	return pending, nil
}

// rejectUnknownScopes rejects migration records not wired by the current entry point.
func rejectUnknownScopes(ctx context.Context, db *sql.DB, knownScopes map[string]struct{}) error {
	tables := []struct {
		name  string
		query string
	}{
		{name: "schema_migrations", query: "SELECT scope FROM schema_migrations"},
		{name: "schema_migration_failures", query: "SELECT scope FROM schema_migration_failures"},
		{name: "schema_migration_attempts", query: "SELECT scope FROM schema_migration_attempts"},
	}

	var err error
	for _, table := range tables {
		err = rejectUnknownScopesInTable(ctx, db, knownScopes, table.name, table.query)
		if err != nil {
			return err
		}
	}

	return nil
}

func rejectUnknownScopesInTable(
	ctx context.Context,
	db *sql.DB,
	knownScopes map[string]struct{},
	table, query string,
) error {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("check scopes in %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var scope string

		err = rows.Scan(&scope)
		if err != nil {
			return fmt.Errorf("read scope from %s: %w", table, err)
		}

		if _, exists := knownScopes[scope]; !exists {
			return fmt.Errorf("%s has scope %s: %w", table, scope, errUnknownMigrationScope)
		}
	}

	err = rows.Err()
	if err != nil {
		return fmt.Errorf("list scopes in %s: %w", table, err)
	}

	return nil
}

func appliedMigrationNames(ctx context.Context, db *sql.DB, scope string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM schema_migrations WHERE scope = ?`, scope)
	if err != nil {
		return nil, fmt.Errorf("list applied migrations for %s: %w", scope, err)
	}
	// rows.Next が false を返した時点で rows は閉じている。途中で抜けたときだけ閉じる意味がある。
	defer func() { _ = rows.Close() }()

	var names []string

	for rows.Next() {
		var name string

		err = rows.Scan(&name)
		if err != nil {
			return nil, fmt.Errorf("read applied migration for %s: %w", scope, err)
		}

		names = append(names, name)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list applied migrations for %s: %w", scope, err)
	}

	return names, nil
}

func applyMarkedMigration(
	ctx context.Context,
	db *sql.DB,
	scope string,
	migrations fs.FS,
	name string,
) error {
	script, err := fs.ReadFile(migrations, name)
	if err != nil {
		return fmt.Errorf("read migration %s/%s: %w", scope, name, err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s/%s: %w", scope, name, err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO schema_migration_failures (scope, name) VALUES (?, ?)`, scope, name)
	if err != nil {
		return errors.Join(
			fmt.Errorf("mark migration %s/%s pending: %w", scope, name, err),
			tx.Rollback(),
		)
	}

	err = applyInTx(ctx, tx, scope, name, string(script))
	if err != nil {
		return recordMigrationFailure(ctx, db, scope, name,
			errors.Join(err, tx.Rollback()))
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM schema_migration_failures WHERE scope = ?`, scope)
	if err != nil {
		return recordMigrationFailure(
			ctx,
			db,
			scope,
			name,
			errors.Join(
				fmt.Errorf("clear migration marker %s/%s: %w", scope, name, err),
				tx.Rollback(),
			),
		)
	}

	err = tx.Commit()
	if err != nil {
		return recordMigrationFailure(ctx, db, scope, name,
			fmt.Errorf("commit migration %s/%s: %w", scope, name, err))
	}

	return nil
}

func recordMigrationFailure(
	ctx context.Context,
	db *sql.DB,
	scope, name string,
	migrationErr error,
) error {
	if ctx.Err() != nil {
		return migrationErr
	}

	markCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), migrationFailureTimeout)
	defer cancel()

	var applied int

	queryErr := db.QueryRowContext(markCtx,
		`SELECT COUNT(*) FROM schema_migrations WHERE scope = ? AND name = ?`, scope, name).
		Scan(&applied)
	if queryErr == nil && applied > 0 {
		return migrationErr
	}

	_, markerErr := db.ExecContext(markCtx,
		`INSERT INTO schema_migration_failures (scope, name) VALUES (?, ?)`, scope, name)
	if markerErr != nil {
		wrappedMarkerErr := fmt.Errorf("record failed migration %s/%s: %w", scope, name, markerErr)
		if queryErr != nil {
			return errors.Join(migrationErr,
				fmt.Errorf("check migration %s/%s after failure: %w", scope, name, queryErr),
				wrappedMarkerErr)
		}

		return errors.Join(migrationErr, wrappedMarkerErr)
	}

	return migrationErr
}

func beginMigrationAttempt(ctx context.Context, db *sql.DB, scope, name string) (string, error) {
	var (
		generation  string
		attemptName string
	)

	err := db.QueryRowContext(ctx,
		`SELECT name, generation FROM schema_migration_attempts WHERE scope = ?`, scope,
	).Scan(&attemptName, &generation)
	if err == nil {
		databasePath, pathErr := mainDatabasePath(ctx, db)
		if pathErr != nil {
			return "", pathErr
		}

		if databasePath == "" {
			return "", nil // in-memory test database
		}

		backupPath := migrationBackupPath(databasePath, scope, attemptName, generation)

		_, err = os.Stat(backupPath)
		if err != nil {
			return "", fmt.Errorf("find migration backup %s: %w", backupPath, err)
		}

		return backupPath, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("find migration attempt for %s: %w", scope, err)
	}

	databasePath, err := mainDatabasePath(ctx, db)
	if err != nil {
		return "", err
	}

	generation, err = newMigrationGeneration()
	if err != nil {
		return "", fmt.Errorf("create migration generation for %s: %w", scope, err)
	}

	backupPath := ""
	if databasePath != "" {
		backupPath = migrationBackupPath(databasePath, scope, name, generation)

		err = createMigrationBackup(ctx, db, backupPath)
		if err != nil {
			return "", err
		}
	}

	_, err = db.ExecContext(ctx,
		`INSERT INTO schema_migration_attempts (scope, name, generation) VALUES (?, ?, ?)`,
		scope,
		name,
		generation,
	)
	if err != nil {
		return "", fmt.Errorf("record migration attempt for %s: %w", scope, err)
	}

	return backupPath, nil
}

func finishMigrationAttempt(ctx context.Context, db *sql.DB, scope string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM schema_migration_attempts WHERE scope = ?`, scope)
	if err != nil {
		return fmt.Errorf("finish migration attempt for %s: %w", scope, err)
	}

	return nil
}

func newMigrationGeneration() (string, error) {
	var value [16]byte

	_, err := rand.Read(value[:])
	if err != nil {
		return "", fmt.Errorf("read random generation: %w", err)
	}

	return hex.EncodeToString(value[:]), nil
}

func migrationBackupPath(databasePath, scope, name, generation string) string {
	return databasePath + ".before-" + scope + "-" + name + "-" + generation + ".db"
}

func mainDatabasePath(ctx context.Context, db *sql.DB) (string, error) {
	var databasePath string

	rows, err := db.QueryContext(ctx, `PRAGMA database_list`)
	if err != nil {
		return "", fmt.Errorf("find database path: %w", err)
	}
	// rows.Next が false を返した時点で rows は閉じている。途中で抜けたときだけ閉じる意味がある。
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			sequence   int
			name, path string
		)

		err = rows.Scan(&sequence, &name, &path)
		if err != nil {
			return "", fmt.Errorf("read database path: %w", err)
		}

		if name == "main" {
			databasePath = path
		}
	}

	err = rows.Err()
	if err != nil {
		return "", fmt.Errorf("find database path: %w", err)
	}

	return databasePath, nil
}

func createMigrationBackup(ctx context.Context, db *sql.DB, backupPath string) error {
	temporary, err := os.CreateTemp(
		filepath.Dir(backupPath),
		"."+filepath.Base(backupPath)+".tmp-*",
	)
	if err != nil {
		return fmt.Errorf("create temporary migration backup for %s: %w", backupPath, err)
	}

	temporaryPath := temporary.Name()

	err = temporary.Close()
	if err != nil {
		_ = os.Remove(temporaryPath)

		return fmt.Errorf("close temporary migration backup %s: %w", temporaryPath, err)
	}

	defer func() { _ = os.Remove(temporaryPath) }()

	_, err = db.ExecContext(ctx, `VACUUM INTO ?`, temporaryPath)
	if err != nil {
		return fmt.Errorf("create migration backup %s: %w", backupPath, err)
	}

	err = os.Link(temporaryPath, backupPath)
	if err != nil {
		return fmt.Errorf("publish migration backup %s: %w", backupPath, err)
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
