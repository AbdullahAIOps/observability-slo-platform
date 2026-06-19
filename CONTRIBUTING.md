# Contributing

## Local checks before a PR
```bash
make lint        # helm lint + helmfile lint + promtool check rules
make template    # render helmfile + kustomize (no apply)
make validate    # kubeconform against the K8s schema
```

## Conventions
- Pin all chart versions in `helmfile.yaml`; bump via PR (Renovate-friendly).
- SLOs are authored in `monitoring/slo/*.slo.yaml`; regenerate rules with
  `make slo-generate` (do not hand-edit generated rules without updating the spec).
- Dashboards are JSON under `monitoring/dashboards/` and shipped as ConfigMaps
  via Kustomize; keep the `grafana_dashboard` generator label intact.
- Conventional Commits for messages (e.g. `feat: add latency SLO`).
