# Chapter 10: Circuit Breaker State

Run:

```bash
go test -race ./10-resiliency/breaker
```

The test drives closed, open, half-open, and recovered behavior with a controlled
clock. A production breaker also needs per-operation scoping, failure
classification, metrics, and careful tuning.
