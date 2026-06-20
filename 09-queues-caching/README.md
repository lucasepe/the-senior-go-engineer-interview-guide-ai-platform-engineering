# Chapter 09: Duplicate Delivery and Cache Expiration

Run:

```bash
go test -race ./09-queues-caching/...
```

The consumer keeps deduplication and the business update in one critical section,
mirroring a database transaction. The cache uses an injectable clock so expiration
tests do not sleep.
