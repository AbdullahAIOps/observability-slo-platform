SHELL := /bin/bash
ENV ?= default
GRAFANA_NS ?= monitoring

.PHONY: help deps lint template validate deploy slo-generate demo-telemetry \
        port-forward-grafana port-forward-prometheus destroy

help: ## Show targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	 awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-26s\033[0m %s\n",$$1,$$2}'

deps: ## Add Helm repos and resolve chart deps
	helmfile -e $(ENV) deps

lint: ## Lint the app chart and helmfile, and check the Prometheus rules
	helm lint ./app/chart
	helmfile -e $(ENV) lint
	@for f in monitoring/rules/*.yaml; do echo "promtool: $$f"; promtool check rules "$$f"; done

template: ## Render everything without applying
	helmfile -e $(ENV) template > /dev/null && echo "helmfile template OK"
	kubectl kustomize monitoring/ > /dev/null && echo "kustomize build OK"

validate: ## Validate rendered manifests against the K8s API schema
	helmfile -e $(ENV) template | kubeconform -strict -ignore-missing-schemas -summary
	kubectl kustomize monitoring/ | kubeconform -strict -ignore-missing-schemas -summary

deploy: ## Install platform (Helmfile) + rules/dashboards (Kustomize)
	helmfile -e $(ENV) sync
	kubectl apply -k monitoring/

slo-generate: ## Regenerate the SLO PrometheusRule from the Sloth spec
	sloth generate -i monitoring/slo/demo-app.slo.yaml -o monitoring/rules/slo-demo-app.yaml

demo-telemetry: ## Fire the telemetrygen job (OTLP -> Collector -> Tempo)
	kubectl apply -f monitoring/telemetry/telemetrygen-job.yaml

port-forward-grafana: ## Grafana on http://localhost:3000
	kubectl -n $(GRAFANA_NS) port-forward svc/kps-grafana 3000:80

port-forward-prometheus: ## Prometheus on http://localhost:9090
	kubectl -n $(GRAFANA_NS) port-forward svc/kps-prometheus 9090:9090

destroy: ## Remove everything
	-kubectl delete -k monitoring/
	helmfile -e $(ENV) destroy
