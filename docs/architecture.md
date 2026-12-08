# Architecture and decisions

Browser -> local Nginx -> Go HTTP service -> embedded static status UI. Prometheus scrapes aggregate metrics directly; Grafana queries Prometheus. An optional bounded custom OTLP/HTTP JSON exporter sends /api/info spans to the OpenTelemetry Collector. It does not collect query strings, request headers, or payloads. Queue overflow and failed exports drop spans; no durability or distributed propagation is claimed.

Kubernetes uses a non-root scratch image, bounded resources, readiness/liveness probes, rolling updates and a disruption budget. Staging and production-like Helm profiles are tested in separate kind namespaces. Terraform optionally manages Helm on an existing cluster.

## Threat boundaries

Only loopback ports are published by Compose. Nginx blocks /metrics, and Kubernetes uses ClusterIP. Metrics and collector are unauthenticated and must remain internal. Grafana credentials are supplied from an ignored local secret file, never committed. This is not a managed secret store. A real public deployment needs TLS, ingress policy, authenticated observability, network policies, image digest pinning, dependency scanning and an appropriate secret manager. Terraform state must not be committed. Graceful shutdown has a bounded timeout; workload-specific draining and rolling update behavior require cluster tests.
