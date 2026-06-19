# Architecture

The platform implements the three pillars of observability (metrics, logs,
traces) and layers SLO-based, multi-burn-rate alerting on top.

```mermaid
flowchart LR
  subgraph apps["Workloads (ns: demo)"]
    app["demo-app\nRED /metrics"]
    tg["telemetrygen\n(on demand)"]
  end

  subgraph obs["Observability (ns: monitoring)"]
    otel["OTel Collector\n(gateway)"]
    prom["Prometheus\n(+remote-write rx,\nexemplars)"]
    tempo["Tempo\n(+metrics-generator)"]
    loki["Loki\n(SingleBinary)"]
    am["Alertmanager"]
    graf["Grafana"]
  end

  app -- "ServiceMonitor scrape" --> prom
  app -- "OTLP (optional SDK)" --> otel
  tg  -- "OTLP traces" --> otel

  otel -- "traces (OTLP)" --> tempo
  otel -- "logs (OTLP/HTTP)" --> loki
  otel -- "metrics (:8889 scrape)" --> prom
  tempo -- "span metrics (remote_write)" --> prom

  prom -- "alerts" --> am
  prom --> graf
  loki --> graf
  tempo --> graf
```

## Signal paths

**Metrics (reliable, drives SLOs).** `demo-app` exposes a hand-rolled
`/metrics` endpoint; a `ServiceMonitor` makes Prometheus scrape it directly.
The SLO recording/alerting rules are computed from these series, so the SLO
machinery does not depend on the OTLP path being healthy.

**Traces.** Any OTLP source (the `telemetrygen` job, or `demo-app` once wrapped
with the OTel SDK/auto-instrumentation) ships spans to the Collector, which
exports them to Tempo. Tempo's metrics-generator emits span/service-graph
metrics back into Prometheus via remote-write.

**Logs.** OTLP logs flow through the Collector to Loki. Grafana's Loki
datasource has a derived field that turns `trace_id=…` into a link to the Tempo
trace; the Tempo datasource links back to logs and renders a service map from
Prometheus — full cross-signal correlation.

## Deployment surface
- **Helmfile** installs the five platform/app releases (`helmfile sync`).
- **Kustomize** ships the cluster CRs and dashboards (`kubectl apply -k monitoring/`).
- **Helm** packages the demo workload (referenced as a local chart by Helmfile).

See `docs/adr/` for why each tool was chosen.
