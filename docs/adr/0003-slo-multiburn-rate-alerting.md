# 3. SLO-based multi-burn-rate alerting

Date: 2026-01-05

## Status
Accepted

## Context
Static threshold alerts are both noisy and slow, and they do not express risk to
a reliability target.

## Decision
Define SLOs and alert on **multi-window, multi-burn-rate** error-budget
consumption (Google SRE Workbook). Author SLOs as a Sloth spec
(`monitoring/slo/demo-app.slo.yaml`) and ship the generated `PrometheusRule`.
Page on fast burn (14.4×/6×), ticket on slow burn (3×/1×).

## Alternatives considered
- **Pyrra** (CRD + UI) — strong, but adds an in-cluster operator/CRD dependency;
  Sloth specs + committed rules keep the repo operator-free and reviewable.
- **Hand-maintained threshold alerts** — rejected (noisy, no budget semantics).

## Consequences
Alerts map to real SLO risk. The generated rules are committed so reviewers can
read them without running Sloth.
