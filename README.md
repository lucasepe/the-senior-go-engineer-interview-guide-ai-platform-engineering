# The Senior Go Engineer Interview Guide: AI Platform Engineering

Production-Grade Go, LLM Platforms, RAG, Vector Search, and Cloud Native Systems

This repository contains the source code that accompanies the book [*The Senior
Go Engineer Interview Guide: AI Platform Engineering*](https://leanpub.com/the-senior-go-engineer-interview-guide-ai-platform-engineering).

https://leanpub.com/the-senior-go-engineer-interview-guide-ai-platform-engineering

Prepare for senior Go interviews, or for the jump from mid-level to senior, with
a focus on AI platform engineering: LLM gateways, RAG, vector search,
Kubernetes, observability, concurrency ownership, and production failure modes.

Includes interview questions, senior-level answer rubrics, executable Go
examples, and a production-oriented RAG service capstone you can run, test,
break, and explain.

Each example is deliberately small: it demonstrates one interview-relevant idea
without hiding it behind a framework.


## Verify Everything

From the repository root:

```bash
go test ./...
go test -race ./...
go vet ./...
```

Run an individual program with:

```bash
go run ./03-goroutines/bounded
```

Chapters 17 and 18 form a small AI-platform path: admission-controlled model
streaming followed by tenant-scoped retrieval. The implementations remain
deterministic and vendor-neutral so their contracts can be tested locally.

Chapter 22 combines those concepts into a complete HTTP service with ingestion,
SSE query streaming, citations, quotas, metrics, probes, graceful shutdown, a
Dockerfile, Kubernetes manifests, and an end-to-end tutorial.

## Editorial Rules

Every example should:

- have one clear learning objective;
- compile and run independently;
- include tests when behavior can be asserted;
- document goroutine, channel, and resource ownership;
- use the standard library unless an external dependency teaches something
  essential;
- prefer explicit, readable code over compact tricks;
- explain production limitations rather than pretending a teaching example is a
  complete library.

The examples are companions to the chapters, not substitutes for the reasoning
in the text.
