# Chapter 06: Error Taxonomy at an HTTP Boundary

Run:

```bash
go test ./06-errors-testing/api
```

The package keeps domain error identity separate from HTTP representation.
Expected client errors receive stable codes, while internal details are not sent
to callers.
