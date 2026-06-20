// Package transaction models commit and rollback control flow.
package transaction

import "errors"

// ErrCommitted reports an operation attempted after commit.
var ErrCommitted = errors.New("transaction already committed")

// Tx stages values until Commit.
type Tx struct {
	target    *[]string
	staged    []string
	committed bool
}

// Begin starts a transaction over target.
func Begin(target *[]string) *Tx {
	return &Tx{target: target}
}

// Add stages a value.
func (tx *Tx) Add(value string) error {
	if tx.committed {
		return ErrCommitted
	}
	tx.staged = append(tx.staged, value)
	return nil
}

// Commit atomically appends all staged values.
func (tx *Tx) Commit() error {
	if tx.committed {
		return ErrCommitted
	}
	*tx.target = append(*tx.target, tx.staged...)
	tx.committed = true
	return nil
}

// Rollback discards staged values unless Commit already succeeded.
func (tx *Tx) Rollback() {
	if !tx.committed {
		tx.staged = nil
	}
}
