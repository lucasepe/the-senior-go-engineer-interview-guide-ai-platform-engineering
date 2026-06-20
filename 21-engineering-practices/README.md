# Chapter 21: Requirements to Acceptance Tests

Starting requirement:

> The service should remain reliable under load.

The example turns that sentence into explicit decisions:

- concurrent work is bounded;
- excess work is rejected immediately;
- cancellation remains visible;
- rejection has a stable error identity;
- an acceptance test proves work does not exceed capacity.

Run:

```bash
go test -race ./21-engineering-practices/admission
```

Review exercise: decide whether immediate rejection is correct for an interactive
API, a durable ingestion endpoint, and a background queue consumer. The mechanism
can be identical while the product contract differs.
