# Chapter 13: Structured Request Logging

Run:

```bash
go test ./13-observability/requestlog
```

The middleware records one event at the HTTP boundary and uses the matched route
pattern rather than a raw URL containing high-cardinality identifiers. In a full
service, metrics and traces should use the same stable operation names.
