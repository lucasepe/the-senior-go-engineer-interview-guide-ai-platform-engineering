# Chapter 15: Benchmarking Allocations

Run:

```bash
go test ./15-performance/builder
go test -bench=. -benchmem ./15-performance/builder
```

Both implementations have identical behavior. The benchmark isolates one
allocation question and reports `allocs/op`. It does not claim that string
building is the bottleneck of a real service.
