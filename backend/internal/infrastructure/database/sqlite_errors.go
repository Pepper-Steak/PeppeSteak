package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// IsBusy は err が SQLite の BUSY か LOCKED を含むかを返す。
// 別の書き込みと重なったことを示すので、どのドメインエラーに変えるかは各コンテキストが決める。
func IsBusy(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}

	switch sqliteErr.Code() & 0xff {
	case sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED:
		return true
	default:
		return false
	}
}

// Transact は fn を1つの transaction で実行する。fn が失敗したときと commit に失敗したときは
// rollback する。返すエラーは fn または commit のエラーを包む。
func Transact(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	err = fn(tx)
	if err != nil {
		return errors.Join(err, rollback(tx))
	}

	err = tx.Commit()
	if err != nil {
		return errors.Join(fmt.Errorf("commit transaction: %w", err), rollback(tx))
	}

	return nil
}

// rollback は終了済みの transaction を成功として扱う。
func rollback(tx *sql.Tx) error {
	err := tx.Rollback()
	if err == nil || errors.Is(err, sql.ErrTxDone) {
		return nil
	}

	return fmt.Errorf("rollback transaction: %w", err)
}
