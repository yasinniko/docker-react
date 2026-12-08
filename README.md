# Cloud Native Delivery Platform

A Go reference service for reproducible delivery, deployment safety, and operational verification. This branch replaces the original React tutorial while preserving Git history. It is not a managed PaaS or production certification.

## Quick start

Requires Go 1.25 or Docker. Run `go test -race ./...`, then `go run ./cmd/platform` and open http://localhost:8080. The service exposes /healthz, /readyz, /api/info and /metrics.

## Local monitoring

Create a local-only Grafana password file: `mkdir -p secrets; chmod 700 secrets; (umask 022; test ! -e secrets/grafana_password && openssl rand -hex 24 > secrets/grafana_password)`. The directory is private on the host; the file must be readable by the non-root Grafana container. Do not reuse this local demo password elsewhere. Run `docker compose up --build`. The app is proxied through Nginx at http://localhost:8080; Grafana is at http://localhost:3000; Prometheus at http://localhost:9090. All published ports bind to loopback. Nginx blocks external access to /metrics. The internal collector receives best-effort OTLP/HTTP JSON spans from /api/info and prints basic trace telemetry to logs. This is a minimal custom exporter, not the OpenTelemetry SDK, distributed context propagation, or a persistent tracing backend.

## Kubernetes

Build `docker build -t delivery-platform:dev .` and make the image available to your cluster (for kind, `kind load docker-image delivery-platform:dev`).

```sh
helm lint deploy/helm/platform
helm upgrade --install delivery-platform deploy/helm/platform -n delivery-platform --create-namespace --atomic
kubectl -n delivery-platform rollout status deployment/delivery-platform
kubectl -n delivery-platform port-forward svc/delivery-platform 8080:80
helm history delivery-platform -n delivery-platform
helm rollback delivery-platform <revision> -n delivery-platform --wait
```

Staging and production-like values are provided for isolated namespaces. The cluster workflow uses kind, not a real production cluster. Terraform manages the Helm release against an existing Kubernetes cluster; it does not provision cloud infrastructure. Use either Helm or Terraform, not both for the same release. Set the kube context explicitly and review terraform plan before apply.

## Verification

GitHub Actions runs Go race tests, container smoke tests, Trivy, SBOM, Helm and Terraform validation, an isolated kind rollout/rollback with k6 and a local monitoring integration check. Actual pass/fail and evidence are in Actions; thresholds are not measured results until jobs pass. Third-party actions are pinned to commit SHAs.

See docs/architecture.md and docs/verification.md. No public deployment, real traffic, or production-readiness claim. Image digests, signed release artifacts, managed secrets, persistent tracing and public ingress/TLS remain release hardening requirements.
