# Chapter 07: Optimistic Concurrency

Run:

```bash
go test -race ./07-consistency/versioned
```

The mutex makes this in-memory demonstration race-free. The interview concept is
the version precondition: only a writer that observed the current version may
commit. A database implementation would express the same invariant in an atomic
conditional `UPDATE`.
