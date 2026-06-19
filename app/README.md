# demo-app

Dependency-free Go service that emits RED metrics in Prometheus exposition
format and can inject latency + errors so the SLO/burn-rate alerting can be
exercised end to end.

## Endpoints
| Path | Behaviour |
|------|-----------|
| `/` | 200, negligible latency |
| `/api/work` | 200, 10–300 ms latency |
| `/api/checkout` | 20–200 ms latency; returns 500 at `ERROR_RATE` (default 0.05) |
| `/healthz`, `/readyz` | liveness / readiness |
| `/metrics` | Prometheus metrics (`http_requests_total`, `http_request_duration_seconds`) |

## Env
- `PORT` (default `8080`)
- `ERROR_RATE` (float 0–1, default `0.05`) — drives the error-budget burn

## Build & run
```bash
go build -o demo-app .
ERROR_RATE=0.1 ./demo-app
docker build -t demo-app .
```
