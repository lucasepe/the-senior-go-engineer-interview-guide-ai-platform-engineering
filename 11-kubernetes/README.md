# Chapter 11: Probes and Graceful Shutdown

Run:

```bash
go run ./11-kubernetes/service
curl -i localhost:8080/readyz
```

Stop the process with `Ctrl-C` and observe that readiness fails before the server
drains. The two-second delay is a teaching choice that allows endpoint changes to
propagate; production values must be measured against the actual ingress and load
balancer.

The manifest in `k8s/deployment.yaml` connects the application endpoints to
startup, readiness, and liveness probes.
