# Chapter 12: Scaling on Work

Run:

```bash
go test ./12-autoscaling/scaler
```

The model converts measured processing duration into per-worker capacity, then
considers both arrival rate and backlog. The HPA manifest uses oldest-message age
as an illustrative external metric because CPU may not represent queue urgency.

Real autoscaling also needs metric freshness, startup delay, stabilization,
downstream capacity, and overload policy.
