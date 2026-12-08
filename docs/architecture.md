# Architecture and decisions

Browser -> Go HTTP service -> embedded static status UI. Prometheus scrapes aggregate service metrics; Grafana queries Prometheus. Kubernetes deployment uses two replicas, bounded resources, non-root scratch image, readiness/liveness probes, rolling updates and a disruption budget. Terraform optionally manages Helm on an existing cluster.

The service intentionally has no database, identity provider, public ingress or write API. Go replaces the old CRA tutorial to minimize dependencies and make the operational surface explicit. The previous branch and commit history are retained. The local monitoring stack is not a hardened public deployment.

## Threat boundaries

Only loopback ports are published by Compose. Kubernetes uses ClusterIP. Metrics are unauthenticated and must remain internal. A public deployment needs TLS, ingress policy, authenticated observability, network policies, image digest pinning, dependency scanning and an appropriate secret store. Terraform state must not be committed. Graceful shutdown has a bounded timeout; workload-specific draining and rolling update behavior require cluster tests.
