package outbox

import (
	"errors"
	"testing"
)

// TestCreateOrderWritesOutboxAtomically verifies that the order and its outbox
// event are committed together, and duplicate orders do not create extra events.
func TestCreateOrderWritesOutboxAtomically(t *testing.T) {
	store := NewStore()
	order := Order{ID: "order-1", CustomerID: "customer-1"}
	event := Event{ID: "event-1", Topic: "orders.created", OrderID: order.ID}

	if err := store.CreateOrder(order, event); err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	// The event must be visible only after the order write succeeds.
	if got := store.PendingEvents(); len(got) != 1 || got[0] != event {
		t.Fatalf("PendingEvents() = %v, want [%v]", got, event)
	}

	// A duplicate order should fail and must not enqueue a second event.
	err := store.CreateOrder(order, Event{ID: "event-2"})
	if !errors.Is(err, ErrOrderExists) {
		t.Fatalf("duplicate CreateOrder() error = %v, want ErrOrderExists", err)
	}
	// Pending event count proves the failed transaction did not partially commit.
	if got := len(store.PendingEvents()); got != 1 {
		t.Fatalf("pending events = %d, want 1", got)
	}
}
