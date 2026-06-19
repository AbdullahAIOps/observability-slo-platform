# Runbook: demo-app high error rate / target missing

**Alerts:** `DemoAppTargetMissing`, `DemoAppAvailabilityErrorBudgetBurnFast`

## Impact
Requests to `demo-app` are failing (5xx) or Prometheus cannot scrape it. The
availability SLO is at risk.

## First checks
1. Grafana → **demo-app — RED overview**: is error ratio elevated, and on which
   path? Is request rate normal?
2. Targets: `up{job="demo-app"}` — are all pods being scraped?
3. Pods: `kubectl get pods -n demo -l app.kubernetes.io/name=demo-app`.

## Likely causes & actions
- **Target missing** → ServiceMonitor label/selector drift, or pods not Ready.
  Check the `release: kps` label on the ServiceMonitor and pod readiness probes.
- **Elevated 5xx** → for the demo this is driven by `ERROR_RATE`; in a real app,
  inspect recent deploys, dependency health, and error logs in Loki
  (`{namespace="demo"} | json | level="error"`), pivoting to the trace via the
  `TraceID` derived field.
- **Sudden spike post-deploy** → roll back: `helm rollback demo-app -n demo`.

## Mitigation for the demo
```bash
helm upgrade demo-app ./app/chart -n demo --set errorRate=0.05
```

## Escalate
If error budget burn continues after mitigation, page the service owner and open
an incident.
