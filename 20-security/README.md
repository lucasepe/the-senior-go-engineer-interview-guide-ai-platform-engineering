# Chapter 20: Tenant Boundaries

Run:

```bash
go test -race ./20-security/tenant
```

The example keeps tenant identity explicit in authorization, cache keys, and
quota state. Authentication middleware must construct `Principal` from trusted
claims; request payloads must not choose their own tenant.
