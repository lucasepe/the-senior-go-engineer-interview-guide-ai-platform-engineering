// Package consumer demonstrates idempotent at-least-once message handling.
package consumer

import (
	"errors"
	"sync"
)

// ErrInsufficientFunds reports a rejected debit.
var ErrInsufficientFunds = errors.New("insufficient funds")

// Event represents a uniquely identifiable debit request.
type Event struct {
	ID     string
	Amount int64
}

// Account applies each event ID at most once.
type Account struct {
	mu        sync.Mutex
	balance   int64
	processed map[string]struct{}
}

// NewAccount creates an Account with an opening balance.
func NewAccount(balance int64) *Account {
	return &Account{
		balance:   balance,
		processed: make(map[string]struct{}),
	}
}

// ApplyDebit atomically records the event and updates the balance.
func (a *Account) ApplyDebit(event Event) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, duplicate := a.processed[event.ID]; duplicate {
		return nil
	}
	if event.Amount > a.balance {
		return ErrInsufficientFunds
	}

	a.balance -= event.Amount
	a.processed[event.ID] = struct{}{}
	return nil
}

// Balance returns the current balance.
func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}
