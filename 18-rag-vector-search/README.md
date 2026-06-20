# Chapter 18: Mini RAG Retrieval Pipeline

Run:

```bash
go test -race ./18-rag-vector-search/...
```

The pipeline demonstrates stable chunking, an embedding interface, exact cosine
search, ranking, and tenant filtering. The deterministic test embedder makes
behavior reproducible; it is not a semantic embedding model.

Production systems add durable ingestion state, embedding versioning, ACL-aware
filters, approximate indexes, hybrid retrieval, reranking, citations, evaluation,
and operational telemetry.
