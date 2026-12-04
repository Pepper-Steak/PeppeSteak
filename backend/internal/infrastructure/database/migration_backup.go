package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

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
