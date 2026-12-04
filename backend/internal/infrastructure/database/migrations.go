package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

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
