# Runbook: error-budget burn

**Alerts:** `DemoAppAvailabilityErrorBudgetBurnFast` (page),
`DemoAppAvailabilityErrorBudgetBurnSlow` (ticket),
`ObservabilityComponentDown`, `PrometheusRemoteWriteBehind`.

## Concept
These alerts fire on **how fast** the availability error budget is being spent
(see `docs/slo-methodology.md`), not on a fixed error threshold. Fast burn =
page; slow burn = ticket.

## First checks
1. Grafana → **demo-app — SLO & error budget**: current burn rate (1h) and
   budget remaining (30d).
2. Which window pair tripped? Fast = `ratio_rate5m` + `ratio_rate1h`; slow =
   longer windows. This tells you whether it is an acute incident or a chronic
   drain.
3. Cross-check `DemoAppTargetMissing` and `ObservabilityComponentDown` — a
   scrape/pipeline gap can masquerade as availability loss.

## Actions
- **Acute (fast burn)** → treat as an incident; follow `high-error-rate.md` to
  stop the bleeding (rollback / mitigate), then confirm burn rate drops.
- **Chronic (slow burn)** → no page, but the budget will run out: schedule
  reliability work, freeze risky changes if the budget is nearly gone.
- **Pipeline alerts** (`ObservabilityComponentDown`, `PrometheusRemoteWriteBehind`)
  → telemetry is degraded; restore Loki/Tempo/Collector or the remote-write
  receiver before trusting the SLO numbers.

## Budget policy (example)
- Budget remaining > 50%: normal change velocity.
- 10–50%: increased review, prioritise reliability fixes.
- < 10%: change freeze except reliability/security until budget recovers.
