// Package pagination demonstrates stable cursor pagination.
package pagination

import (
	"errors"
	"slices"
	"time"
)

// Item has a total ordering defined by CreatedAt and ID.
type Item struct {
	ID        string
	CreatedAt time.Time
}

// Cursor identifies the last item returned by a previous page.
type Cursor struct {
	ID        string
	CreatedAt time.Time
}

// Page returns items after cursor in ascending order.
func Page(items []Item, cursor *Cursor, limit int) ([]Item, *Cursor, error) {
	if limit <= 0 {
		return nil, nil, errors.New("limit must be positive")
	}

	ordered := slices.Clone(items)
	slices.SortFunc(ordered, compare)

	start := 0
	if cursor != nil {
		start, _ = slices.BinarySearchFunc(ordered, Item{
			ID: cursor.ID, CreatedAt: cursor.CreatedAt,
		}, compare)
		for start < len(ordered) && compareCursor(ordered[start], *cursor) <= 0 {
			start++
		}
	}

	end := min(start+limit, len(ordered))
	result := slices.Clone(ordered[start:end])
	if len(result) == 0 {
		return result, nil, nil
	}

	last := result[len(result)-1]
	next := &Cursor{ID: last.ID, CreatedAt: last.CreatedAt}
	return result, next, nil
}

func compare(a, b Item) int {
	if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
		return order
	}
	if a.ID < b.ID {
		return -1
	}
	if a.ID > b.ID {
		return 1
	}
	return 0
}

func compareCursor(item Item, cursor Cursor) int {
	return compare(item, Item{ID: cursor.ID, CreatedAt: cursor.CreatedAt})
}
