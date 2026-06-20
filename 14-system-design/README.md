# Chapter 14: Transactional Outbox

Run:

```bash
go test -race ./14-system-design/outbox
```

The example models the key invariant: domain state and the event to publish are
recorded in one transaction boundary. A production implementation needs a durable
database transaction, a relay, publisher retries, idempotent consumers, retention,
and observability for old pending records.
