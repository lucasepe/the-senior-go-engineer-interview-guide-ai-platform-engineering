# Chapter 19: Production Kubernetes Policy

Inspect:

```bash
kubectl apply --dry-run=client -f 19-production-kubernetes/k8s/platform.yaml
```

The manifest demonstrates explicit workload identity, disabled token mounting,
default-deny networking, bounded Job retries, a deadline, resource requests, and
topology spreading. A real deployment must add the precise egress and identity
permissions it requires.
