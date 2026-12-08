# Cloud Native Delivery Platform

A small Go reference service for practicing reproducible application delivery, deployment safety, and operational verification. This replaces the original React tutorial on a separate development branch; its history is preserved. It is not a managed PaaS or a production certification.

## Quick start

Requires Go 1.25 or Docker. Run `go test -race ./...`, then `go run ./cmd/platform` and open http://localhost:8080. The service exposes /healthz, /readyz, /api/info and /metrics. Metrics are aggregate request counts, in-flight requests and latency histograms, excluding probes and scrape requests. No credentials or external data are required for the service.

### Local monitoring

Set a strong local-only Grafana password in GRAFANA_ADMIN_PASSWORD, then run `docker compose up --build`. Dashboard: http://localhost:3000; Prometheus: http://localhost:9090. Compose publishes only on loopback. Do not expose these interfaces to the internet.

### Kubernetes

Build `docker build -t delivery-platform:dev .` and make the image available to your cluster (for kind, `kind load docker-image delivery-platform:dev`).

```sh
helm lint deploy/helm/platform
helm upgrade --install delivery-platform deploy/helm/platform -n delivery-platform --create-namespace --atomic
kubectl -n delivery-platform rollout status deployment/delivery-platform
kubectl -n delivery-platform port-forward svc/delivery-platform 8080:80
helm history delivery-platform -n delivery-platform
# after a second deployment, rollback to a known good revision:
helm rollback delivery-platform <revision> -n delivery-platform --wait
```

Terraform manages the same Helm release against an existing Kubernetes cluster; it does not provision cloud infrastructure. Use either Helm or Terraform, not both for the same release. Set the kube context explicitly and review terraform plan before apply.

### Verification

Run `k6 run tests/load/smoke.js` against a running local service. Thresholds are acceptance targets, not measured results. See docs/architecture.md and docs/verification.md.

## Scope and status

Initial implementation includes the reference service, tests, container, Helm deployment, Terraform release management, local Prometheus/Grafana and load test. See the draft pull request for validation status. No public deployment, real traffic, benchmark results, or production-readiness claim. Image tags are not yet digest-pinned; external ingress/TLS, tracing, SBOM, signed artifacts, and multi-environment deployment remain follow-up work.
