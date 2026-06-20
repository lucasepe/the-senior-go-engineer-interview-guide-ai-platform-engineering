# Chapter 17: Model Gateway

Run:

```bash
go test -race ./17-llm-platform/gateway
```

The gateway owns admission control and stream forwarding. Cancellation is observed
while waiting for capacity, reading from the provider, and writing to the caller.
A real gateway also needs authentication, provider-specific classification,
usage accounting, telemetry, and privacy policy.
