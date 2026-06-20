# Chapter 02: Consumer-Owned Interfaces

This example demonstrates:

- a narrow interface defined by its consumer;
- a concrete implementation returned by a constructor;
- contextual error wrapping that preserves the original cause;
- explicit concurrency guarantees in the in-memory store.

Run:

```bash
go test ./02-language/store
```

Notice that `Service` does not know how users are stored. It depends only on the
single operation it needs.
