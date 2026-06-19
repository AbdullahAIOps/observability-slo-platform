# observability-slo-platform

[![ci](https://github.com/AbdullahAIOps/observability-slo-platform/actions/workflows/ci.yaml/badge.svg)](https://github.com/AbdullahAIOps/observability-slo-platform/actions/workflows/ci.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Helm](https://img.shields.io/badge/Helm-Helmfile-0F1689?logo=helm&logoColor=white)](helmfile.yaml)
[![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-Collector-425CC7?logo=opentelemetry&logoColor=white)](platform/opentelemetry-collector.values.yaml)

A production-shaped observability platform for Kubernetes: the **three pillars**
(metrics, logs, traces) wired together with cross-signal correlation, plus
**SLO-based multi-burn-rate alerting and error budgets** — the part most
monitoring setups skip.

Cloud-agnostic: runs on any conformant cluster (e.g. the EKS cluster from
[`eks-gitops-platform`](https://github.com/AbdullahAIOps/eks-gitops-platform) or
an AKS cluster), or on `kind`/`minikube` for review.

## What this demonstrates

- **Metrics** — kube-prometheus-stack (Prometheus, Alertmanager, Grafana,
  node-exporter, kube-state-metrics), exemplars enabled, remote-write receiver on.
- **Logs** — Loki (single-binary, TSDB index), ingested over OTLP.
- **Traces** — Tempo with the metrics-generator emitting span/service-graph
  metrics back into Prometheus.
- **OpenTelemetry Collector** as a vendor-neutral hub: OTLP in →
  `k8sattributes` enrichment → traces to Tempo, logs to Loki, metrics to a
  Prometheus exporter (RBAC declared explicitly, no presets).
- **SLOs & error budgets** — multi-window, multi-burn-rate alerting (Google SRE
  Workbook) authored as a Sloth spec and shipped as a `PrometheusRule`; fast
  burn pages, slow burn tickets. See [`docs/slo-methodology.md`](docs/slo-methodology.md).
- **Dashboards as code** — RED overview + SLO/error-budget dashboards delivered
  as ConfigMaps the Grafana sidecar auto-imports.
- **Cross-signal correlation** — logs↔traces (derived `TraceID` field), trace
  service map from metrics, trace→logs jump.
- **Runbooks** linked directly from every alert's `runbook_url`.
- **Delivery** — Helmfile for charts, Kustomize for CRs/dashboards, a local Helm
  chart for the demo workload; CI lints, renders, and validates everything.

## Architecture

See [`docs/architecture.md`](docs/architecture.md) for the full diagram and
signal paths. In short: the demo app is scraped directly by Prometheus (the
reliable path that drives SLOs), while the OTel Collector handles the OTLP
fan-out to Tempo/Loki/Prometheus.

## Repository layout

```
app/                         dependency-free Go RED-metrics service + Helm chart
helmfile.yaml                platform + app releases (environments: default, prod)
environments/                per-environment values (retention, replicas, error rate)
platform/                    Helm values: kube-prometheus-stack, loki, tempo, otel-collector
monitoring/
  rules/                     PrometheusRules: RED recording, platform alerts, SLO burn-rate
  slo/                       Sloth SLO spec (source of the SLO rules)
  dashboards/                Grafana dashboards (JSON) -> ConfigMaps
  telemetry/                 telemetrygen job (OTLP -> Collector -> Tempo)
  servicemonitor-otel.yaml   scrape the Collector's app-metrics exporter
  kustomization.yaml         ties rules + dashboards together
docs/                        architecture, SLO methodology, runbooks, ADRs
.github/workflows/ci.yaml    lint + render + promtool + kubeconform + JSON validation
```

## Prerequisites
A Kubernetes cluster + `kubectl`, and `helm`, `helmfile`, `kustomize` (versions
in [`.tool-versions`](.tool-versions)). For SLO regeneration: `sloth`.

## Quickstart

```bash
# 1. Platform (metrics, logs, traces, OTel hub) + demo app
helmfile -e default deps
helmfile -e default sync           # or: -e prod

# 2. Rules, ServiceMonitor, and dashboards
kubectl apply -k monitoring/

# 3. Generate traces through the OTLP pipeline
make demo-telemetry

# 4. Open Grafana (admin password is set via values; see caveats)
make port-forward-grafana          # http://localhost:3000
```

Dashboards land in the **Observability SLO Platform** folder: *demo-app — RED
overview* and *demo-app — SLO & error budget*.

## Seeing the SLO machinery work

Raise the demo app's error rate to burn budget on purpose:

```bash
helm upgrade demo-app ./app/chart -n demo --set errorRate=0.3
```

Within minutes the short+long error-budget windows cross the fast threshold and
`DemoAppAvailabilityErrorBudgetBurnFast` fires (severity `critical`). Reset with
`--set errorRate=0.05`. The methodology and the 14.4×/6×/3×/1× burn matrix are
explained in [`docs/slo-methodology.md`](docs/slo-methodology.md).

## Honest caveats

- **Chart versions are pinned** (kube-prometheus-stack `62.7.0`, loki `6.16.0`,
  tempo `1.10.3`, otel-collector `0.108.0`) — confirm/bump to current before
  showcasing; values schemas drift between major chart versions.
- **Validate locally**: this repo was authored and YAML-validated, and the Go
  app is compiled + runtime-tested, but `helm template` / `helmfile template` /
  `promtool check rules` / `kubeconform` should be run against your toolchain
  (CI does exactly this).
- **Tempo metrics-generator** keys vary by chart version — verify before relying
  on span metrics; tracing to Tempo works regardless.
- **The `job` label** on scraped series defaults to the demo-app Service name;
  adjust the rule selectors if your ServiceMonitor sets a different `jobLabel`.
- **Grafana datasource UID** for Prometheus must be `prometheus` for the Tempo
  service-map link; dashboards use a `datasource` template variable so they work
  regardless.
- **Grafana admin password** is a placeholder in values — switch to
  `grafana.admin.existingSecret` for anything real.

## Identity / placeholders already filled in
Image registry `624871930564.dkr.ecr.eu-west-1.amazonaws.com/demo-app`, GitHub
org `AbdullahAIOps`, license holder `Abdullah`. Swap the registry, hostnames,
and Grafana secret for your environment before deploying.
