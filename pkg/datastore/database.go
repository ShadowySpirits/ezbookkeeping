package datastore

import (
	"sync/atomic"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// Database represents a database instance
type Database interface {
	// DatabaseType returns the configured database type.
	DatabaseType() string

	// SetTransactionCommentFullTextSearchEnabled records whether the search index is available.
	SetTransactionCommentFullTextSearchEnabled(enabled bool)

	// IsTransactionCommentFullTextSearchEnabled reports whether the search index is available.
	IsTransactionCommentFullTextSearchEnabled() bool

	// Exec executes a raw SQL statement.
	Exec(c core.Context, sql string, args ...any) error

	// QueryString executes a raw SQL query and returns its values as strings.
	QueryString(c core.Context, sql string) ([]map[string]string, error)

	// NewSession starts a new session with the specified context
	NewSession(c core.Context) DatabaseSession

	// DoTransaction runs a new database transaction
	DoTransaction(c core.Context, fn func(sess DatabaseSession) error) error

	// SetSavePoint sets a save point in the current transaction for Postgres
	SetSavePoint(sess DatabaseSession, savePointName string) error

	// RollbackToSavePoint rolls back to the specified save point in the current transaction for Postgres
	RollbackToSavePoint(sess DatabaseSession, savePointName string) error

	// SyncStructs updates database structs by database models
	SyncStructs(beans ...any) error
}

// XOrmDatabase represents a database instance using xorm
type XOrmDatabase struct {
	databaseType                            string
	engineGroup                             *xorm.EngineGroup
	transactionCommentFullTextSearchEnabled atomic.Bool
}

// NewSession starts a new session with the specified context
func (db *XOrmDatabase) NewSession(c core.Context) DatabaseSession {
	return &XOrmSession{
		Session: db.engineGroup.Context(NewXOrmContextAdapter(c)),
	}
}

// DoTransaction runs a new database transaction
func (db *XOrmDatabase) DoTransaction(c core.Context, fn func(sess DatabaseSession) error) (err error) {
	sess := db.engineGroup.NewSession()

	if c != nil {
		sess.Context(NewXOrmContextAdapter(c))
	}

	defer sess.Close()

	if err = sess.Begin(); err != nil {
		return err
	}

	xormSession := &XOrmSession{
		Session: sess,
	}

	if err = fn(xormSession); err != nil {
		_ = sess.Rollback()
		return err
	}

	if err = sess.Commit(); err != nil {
		return err
	}

	return nil
}

// SetSavePoint sets a save point in the current transaction for Postgres
func (db *XOrmDatabase) SetSavePoint(sess DatabaseSession, savePointName string) error {
	if db.databaseType == settings.PostgresDbType {
		_, err := sess.Exec("SAVEPOINT " + savePointName)
		return err
	}

	return nil
}

// RollbackToSavePoint rolls back to the specified save point in the current transaction for Postgres
func (db *XOrmDatabase) RollbackToSavePoint(sess DatabaseSession, savePointName string) error {
	if db.databaseType == settings.PostgresDbType {
		_, err := sess.Exec("ROLLBACK TO SAVEPOINT " + savePointName)
		return err
	}

	return nil
}

// DatabaseType returns the database type (mysql, postgres, sqlite3)
func (db *XOrmDatabase) DatabaseType() string {
	return db.databaseType
}

// SetTransactionCommentFullTextSearchEnabled sets whether the transaction comment full-text search is available
func (db *XOrmDatabase) SetTransactionCommentFullTextSearchEnabled(enabled bool) {
	db.transactionCommentFullTextSearchEnabled.Store(enabled)
}

// IsTransactionCommentFullTextSearchEnabled returns whether the transaction comment full-text search is available
func (db *XOrmDatabase) IsTransactionCommentFullTextSearchEnabled() bool {
	return db.transactionCommentFullTextSearchEnabled.Load()
}

// Exec executes raw SQL statement
func (db *XOrmDatabase) Exec(c core.Context, sql string, args ...any) error {
	sess := db.engineGroup.Context(NewXOrmContextAdapter(c))
	defer sess.Close()

	sqlAndArgs := make([]any, 0, len(args)+1)
	sqlAndArgs = append(sqlAndArgs, sql)
	sqlAndArgs = append(sqlAndArgs, args...)
	_, err := sess.Exec(sqlAndArgs...)
	return err
}

// QueryString executes a raw SQL query and returns its values as strings.
func (db *XOrmDatabase) QueryString(c core.Context, sql string) ([]map[string]string, error) {
	sess := db.engineGroup.Context(NewXOrmContextAdapter(c))
	defer sess.Close()

	return sess.QueryString(sql)
}

// SyncStructs updates database structs by database models
func (db *XOrmDatabase) SyncStructs(beans ...any) error {
	return db.engineGroup.Sync2(beans...)
}
