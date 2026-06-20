# Chapter 08: Retry Policy and Idempotency

Run:

```bash
go test -race ./08-retries-idempotency/...
```

The retry loop separates mechanism from policy through an explicit error
classifier. The idempotency example makes duplicate execution atomic within one
process. Its package documentation states the durability and recovery behavior a
production implementation still needs.
