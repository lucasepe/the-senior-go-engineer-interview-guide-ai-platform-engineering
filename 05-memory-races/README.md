# Chapter 05: Ownership, Aliasing, and Races

Run:

```bash
go run ./05-memory-races/retention
go test -race ./05-memory-races/snapshot
```

The snapshot example protects more than map access: it prevents callers from
mutating internal state after the lock is released. The retention example gives a
small result its own backing array so a much larger allocation can be reclaimed.
