package datastore

import (
	"sync/atomic"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// Database represents a database instance
type Database struct {
	databaseType                            string
	engineGroup                             *xorm.EngineGroup
	transactionCommentFullTextSearchEnabled atomic.Bool
}

// NewSession starts a new session with the specified context
func (db *Database) NewSession(c core.Context) *xorm.Session {
	return db.engineGroup.Context(NewXOrmContextAdapter(c))
}

// DoTransaction runs a new database transaction
func (db *Database) DoTransaction(c core.Context, fn func(sess *xorm.Session) error) (err error) {
	sess := db.engineGroup.NewSession()

	if c != nil {
		sess.Context(NewXOrmContextAdapter(c))
	}

	defer sess.Close()

	if err = sess.Begin(); err != nil {
		return err
	}

	if err = fn(sess); err != nil {
		_ = sess.Rollback()
		return err
	}

	if err = sess.Commit(); err != nil {
		return err
	}

	return nil
}

// SetSavePoint sets a save point in the current transaction for Postgres
func (db *Database) SetSavePoint(sess *xorm.Session, savePointName string) error {
	if db.databaseType == settings.PostgresDbType {
		_, err := sess.Exec("SAVEPOINT " + savePointName)
		return err
	}

	return nil
}

// RollbackToSavePoint rolls back to the specified save point in the current transaction for Postgres
func (db *Database) RollbackToSavePoint(sess *xorm.Session, savePointName string) error {
	if db.databaseType == settings.PostgresDbType {
		_, err := sess.Exec("ROLLBACK TO SAVEPOINT " + savePointName)
		return err
	}

	return nil
}

// DatabaseType returns the database type (mysql, postgres, sqlite3)
func (db *Database) DatabaseType() string {
	return db.databaseType
}

// SetTransactionCommentFullTextSearchEnabled sets whether the transaction comment full-text search is available
func (db *Database) SetTransactionCommentFullTextSearchEnabled(enabled bool) {
	db.transactionCommentFullTextSearchEnabled.Store(enabled)
}

// IsTransactionCommentFullTextSearchEnabled returns whether the transaction comment full-text search is available
func (db *Database) IsTransactionCommentFullTextSearchEnabled() bool {
	return db.transactionCommentFullTextSearchEnabled.Load()
}

// Exec executes raw SQL statement
func (db *Database) Exec(c core.Context, sql string, args ...any) error {
	sess := db.NewSession(c)
	defer sess.Close()

	sqlAndArgs := make([]interface{}, 0, len(args)+1)
	sqlAndArgs = append(sqlAndArgs, sql)
	for _, arg := range args {
		sqlAndArgs = append(sqlAndArgs, arg)
	}
	_, err := sess.Exec(sqlAndArgs...)
	return err
}
