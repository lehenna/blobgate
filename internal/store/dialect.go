package store

import "database/sql"

// dialect gathers what changes from one database engine to another. The queries
// are the same: written once and valid in all of them.
type dialect interface {
	// bind adapts the "?" parameters of a query.
	bind(query string) string
	// lock makes writing transactions go one at a time: the rules (non-overlapping
	// prefixes, always one admin) read before writing.
	lock(txn) error
	// snapshot are the options to read everything as it is at one instant.
	snapshot() *sql.TxOptions
	// version reads how many migrations have been applied and setVersion stores it.
	version(txn) (int, error)
	setVersion(txn, int) error
	migrations() []string
	// resync continues the numbering after copying rows with their id.
	resync(tx txn, table string) error
	// rule turns the engine's errors into domain errors.
	rule(error) error
}
