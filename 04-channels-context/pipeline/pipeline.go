// Package pipeline demonstrates a cancellable channel pipeline.
package pipeline

import "context"

// Generate emits values until the input is exhausted or the context is canceled.
func Generate(ctx context.Context, values ...int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for _, value := range values {
			select {
			case output <- value:
			case <-ctx.Done():
				return
			}
		}
	}()
	return output
}

// Square transforms every input value and closes its output when complete.
func Square(ctx context.Context, input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for {
			select {
			case value, ok := <-input:
				if !ok {
					return
				}

				select {
				case output <- value * value:
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return output
}
