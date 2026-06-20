# Chapter 22: Production-Oriented RAG Capstone

This project integrates the book's main ideas into one locally runnable service:

- tenant-scoped document ingestion;
- stable chunk replacement;
- deterministic local embeddings;
- exact vector retrieval;
- bounded concurrent queries per tenant;
- cancellation-aware streamed answers;
- citations, metrics, structured logging, probes, and graceful shutdown.

## Run

```bash
go run ./22-capstone/cmd/server
```

In another terminal:

```bash
curl -i \
  -H 'X-Tenant-ID: acme' \
  -H 'Content-Type: application/json' \
  -d '{"id":"go","text":"Go services use contexts to propagate cancellation. Goroutines must have a termination path."}' \
  http://localhost:8080/v1/documents

curl -N \
  -H 'X-Tenant-ID: acme' \
  -H 'Content-Type: application/json' \
  -d '{"question":"How should Go services cancel concurrent work?","limit":3}' \
  http://localhost:8080/v1/query

curl http://localhost:8080/metrics
```

## Verify

```bash
go test -race ./22-capstone/...
go vet ./22-capstone/...
go build ./22-capstone/cmd/server
```

## Deliberate Teaching Substitutions

- `embed.Hashing` is deterministic feature hashing, not a semantic model.
- `store.Memory` is an exact in-memory index, not durable or distributed.
- `model.Extractive` streams retrieved text, not generated model output.
- `X-Tenant-ID` demonstrates identity propagation but is not authentication.
- `/metrics` returns JSON rather than a production metrics exposition format.

These substitutions keep the entire lifecycle executable without credentials.
The interfaces mark where production adapters belong.
