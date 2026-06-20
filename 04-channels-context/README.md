# Chapter 04: Cancellable Pipelines

Run:

```bash
go test -race ./04-channels-context/pipeline
```

Every blocking send and receive has a cancellation path. The sender closes the
channel it owns. The example intentionally avoids buffering so the synchronization
points remain visible.
