# Chapter 16: Storage Contracts

Run:

```bash
go test ./16-databases/...
```

The pagination example makes ordering stable with `(created_at, id)`. The
transaction package is deliberately an in-memory state model: it teaches commit
and rollback control flow, not database isolation or durability.
