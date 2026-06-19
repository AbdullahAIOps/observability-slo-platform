# Runbook: demo-app high latency

**Signal:** `job:http_request_duration_seconds:p95_5m` / `…p99_5m` elevated.

## Impact
Slow responses degrade user experience and can breach a latency SLO.

## First checks
1. Grafana → **demo-app — RED overview** → Latency panel: p95 vs p99, which path?
2. Correlate with request rate (saturation) and pod CPU/memory.
3. Open a slow trace in Tempo (service map → slow span) to find the hot path.

## Likely causes & actions
- **Saturation** → scale out: `kubectl scale deploy/demo-app -n demo --replicas=4`
  (or raise HPA bounds in a real service).
- **Downstream dependency slow** → identify via the trace span breakdown; apply
  timeouts/retries/circuit-breaking.
- **GC / resource limits** → review memory limits and allocation patterns.

## Escalate
If p99 stays above target after scaling and no dependency cause is found,
involve the service owner.
