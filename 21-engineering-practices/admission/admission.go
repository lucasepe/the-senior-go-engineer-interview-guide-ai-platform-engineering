// Package admission turns a vague overload requirement into explicit behavior.
package admission

import (
	"context"
	"errors"
)

// ErrOverloaded reports that work could not start immediately.
var ErrOverloaded = errors.New("service overloaded")

// Controller bounds concurrent work and rejects excess demand.
type Controller struct {
	slots chan struct{}
}

// NewController creates a Controller with capacity concurrent operations.
func NewController(capacity int) *Controller {
	return &Controller{slots: make(chan struct{}, capacity)}
}

// Execute starts operation only when capacity is immediately available.
func (c *Controller) Execute(
	ctx context.Context,
	operation func(context.Context) error,
) error {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return ctx.Err()
	default:
		return ErrOverloaded
	}
	return operation(ctx)
}
