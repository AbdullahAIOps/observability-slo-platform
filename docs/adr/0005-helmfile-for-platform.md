# 5. Helmfile + Kustomize for delivery

Date: 2026-01-05

## Status
Accepted

## Context
The platform is a set of upstream Helm charts plus cluster CRs (PrometheusRules,
ServiceMonitors) and Grafana dashboards. A sibling repo already demonstrates
ArgoCD app-of-apps GitOps.

## Decision
Use **Helmfile** to declare the chart releases and environments
(`helmfile -e prod sync`), and **Kustomize** for the CRs/dashboards
(`kubectl apply -k monitoring/`). The demo workload is a local Helm chart
referenced by Helmfile.

## Alternatives considered
- **ArgoCD** — already shown in the `eks-gitops-platform` repo; repeating it adds
  little here and Helmfile keeps this repo runnable without a GitOps controller.
- **Raw `helm install` scripts** — less declarative, no environment model.

## Consequences
Right tool per job (charts via Helmfile, CRs via Kustomize). Easily wrapped by
ArgoCD/Flux later by pointing them at the same manifests.
