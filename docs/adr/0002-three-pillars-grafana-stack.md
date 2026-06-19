# 2. Grafana-stack for the three pillars

Date: 2026-01-05

## Status
Accepted

## Context
We need metrics, logs, and traces with tight correlation, deployable on any
Kubernetes cluster (EKS or AKS), and runnable on a laptop for review.

## Decision
Adopt the Grafana stack: **kube-prometheus-stack** (Prometheus, Alertmanager,
Grafana, exporters) for metrics, **Loki** for logs, **Tempo** for traces, all
visualised in Grafana. Enable exemplars and configure datasource correlation
(logs↔traces, trace→service-map from metrics).

## Alternatives considered
- **ELK / OpenSearch** for logs — heavier, and weaker native trace/metric
  correlation in one pane.
- **Jaeger** for traces — fine, but Tempo integrates more cleanly with Grafana
  and supports span-metrics generation into Prometheus.
- **Datadog / managed SaaS** — excellent but not portable or self-hostable for a
  vendor-neutral reference.

## Consequences
Single UI, vendor-neutral, OSS. Loki/Tempo run in simple single-binary modes
here; production would move their storage to object stores.
