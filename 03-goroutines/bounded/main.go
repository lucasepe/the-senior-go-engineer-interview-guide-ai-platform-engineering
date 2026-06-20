// Command bounded demonstrates cancellation-aware bounded concurrency.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

type job struct {
	id int
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	jobs := make([]job, 10)
	for i := range jobs {
		jobs[i] = job{id: i + 1}
	}

	if err := processAll(ctx, jobs, 3, process); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// processAll runs at most limit operations concurrently.
//
// It cancels sibling operations after the first error and waits for every
// goroutine it starts before returning.
func processAll(
	ctx context.Context,
	jobs []job,
	limit int,
	operation func(context.Context, job) error,
) error {
	if limit <= 0 {
		return errors.New("concurrency limit must be positive")
	}

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	semaphore := make(chan struct{}, limit)
	errCh := make(chan error, 1)
	var wg sync.WaitGroup

	for _, current := range jobs {
		select {
		case semaphore <- struct{}{}:
		case <-workerCtx.Done():
			wg.Wait()
			return firstError(errCh, workerCtx.Err())
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-semaphore }()

			if err := operation(workerCtx, current); err != nil {
				select {
				case errCh <- fmt.Errorf("job %d: %w", current.id, err):
					cancel()
				default:
				}
			}
		}()
	}

	wg.Wait()
	return firstError(errCh, nil)
}

func firstError(errCh <-chan error, fallback error) error {
	select {
	case err := <-errCh:
		return err
	default:
		return fallback
	}
}

func process(ctx context.Context, current job) error {
	select {
	case <-time.After(100 * time.Millisecond):
		fmt.Println("processed job " + strconv.Itoa(current.id))
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
