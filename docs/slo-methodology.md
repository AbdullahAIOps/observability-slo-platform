# SLO methodology: multi-window, multi-burn-rate alerting

This platform alerts on **error-budget burn rate**, not on raw thresholds. The
approach follows the Google SRE Workbook and is what `monitoring/slo/demo-app.slo.yaml`
encodes (and Sloth generates).

## Definitions
- **SLI** — the measured quality signal. Here: fraction of HTTP requests that
  succeed (non-5xx).
- **SLO** — the target. Here: **99.5%** of requests succeed over a rolling
  **30-day** window.
- **Error budget** — the allowed failure: `1 − 0.995 = 0.005` (0.5%). Over 30
  days that is the total budget you may spend.
- **Burn rate** — how fast you are spending budget relative to "even" spend. A
  burn rate of `1` exhausts the budget exactly at 30 days; `14.4` exhausts it in
  ~50 hours.

## Why burn rate beats a static threshold
A fixed "error rate > 1%" alert is simultaneously too noisy (brief blips page
you) and too slow (a steady 0.6% quietly drains the month). Burn-rate alerting
ties the alert to budget consumption, so severity reflects real risk to the SLO.

## Why *two* windows per alert
Each alert pairs a **long** window (confirms the burn is real, not a blip) with
a **short** window (so the alert clears quickly once the incident is resolved).
Both must breach for the alert to fire — long window for precision, short window
for fast reset.

## The burn-rate matrix (30-day SLO)
| Severity | Burn factor | Long / short windows | Budget consumed if sustained |
|----------|-------------|----------------------|------------------------------|
| Page (critical)  | 14.4 | 1h / 5m   | ~2% of budget in 1h |
| Page (critical)  | 6    | 6h / 30m  | ~5% of budget in 6h |
| Ticket (warning) | 3    | 1d / 2h   | ~10% of budget in 1d |
| Ticket (warning) | 1    | 3d / 6h   | steady drain over the period |

The alert fires when `error_ratio[window] > burn_factor × error_budget`, e.g.
the fast page trips when both `ratio_rate5m` and `ratio_rate1h` exceed
`14.4 × 0.005 = 0.072`.

## How it maps to the rules
`monitoring/rules/slo-demo-app.yaml` contains:
- **Recording rules** `slo:sli_error:ratio_rateXX` for 5m/30m/1h/2h/6h, plus
  1d/3d/30d derived cheaply via `avg_over_time` of the 5m series.
- **Budget bookkeeping** (`slo:objective:ratio`, `slo:error_budget:ratio`,
  `slo:current_burn_rate:ratio`, `slo:period_error_budget_remaining:ratio`) that
  feeds the "SLO & error budget" Grafana dashboard.
- **Two alerts** — `…BurnFast` (page) and `…BurnSlow` (ticket) — each an OR of
  the two window pairs above.

## Exercising it
Raise the demo app's error rate and watch the budget burn:
```bash
helm upgrade demo-app ./app/chart -n demo --set errorRate=0.3
```
Within minutes `ratio_rate5m`/`ratio_rate1h` cross the fast threshold and
`DemoAppAvailabilityErrorBudgetBurnFast` fires.
