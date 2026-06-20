# Chapter 03: Bounded Concurrency

Run:

```bash
go run ./03-goroutines/bounded
go test -race ./03-goroutines/bounded
```

The important parts are not the semaphore syntax. They are the lifecycle
guarantees:

- the parent owns every goroutine;
- sibling work is canceled after the first error;
- the parent waits for all started work;
- waiting for capacity observes cancellation.
