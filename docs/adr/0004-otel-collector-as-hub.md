# 4. OpenTelemetry Collector as the telemetry hub

Date: 2026-01-05

## Status
Accepted

## Context
We want a vendor-neutral ingestion point for traces/metrics/logs and the ability
to enrich and re-route telemetry without touching applications.

## Decision
Run a gateway-mode **OpenTelemetry Collector** (contrib image). It receives
OTLP, enriches with `k8sattributes`, and fans out: traces→Tempo, logs→Loki,
metrics→a Prometheus exporter scraped by a ServiceMonitor.

## Alternatives considered
- **Direct app→backend exporters** — couples apps to backends; no central
  enrichment or routing.
- **Agent (DaemonSet) only** — useful for node/log collection; we keep the
  gateway for OTLP fan-out and can add an agent later.

## Consequences
Backends can change behind the Collector. RBAC for `k8sattributes` is declared
explicitly (no presets) so it is auditable.
