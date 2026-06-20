// Package outbox demonstrates atomic domain updates and event recording.
package outbox

import (
	"errors"
	"sync"
)

// ErrOrderExists reports a duplicate order ID.
var ErrOrderExists = errors.New("order already exists")

// Order is domain state persisted by Store.
type Order struct {
	ID         string
	CustomerID string
}

// Event is a message waiting to be published.
type Event struct {
	ID      string
	Topic   string
	OrderID string
}

// Store represents one transactional database boundary.
type Store struct {
	mu     sync.Mutex
	orders map[string]Order
	outbox []Event
}

// NewStore creates an empty Store.
func NewStore() *Store {
	return &Store{orders: make(map[string]Order)}
}

// CreateOrder atomically persists an order and its integration event.
func (s *Store) CreateOrder(order Order, event Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[order.ID]; exists {
		return ErrOrderExists
	}

	s.orders[order.ID] = order
	s.outbox = append(s.outbox, event)
	return nil
}

// PendingEvents returns an independent copy of unpublished events.
func (s *Store) PendingEvents() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.outbox...)
}
