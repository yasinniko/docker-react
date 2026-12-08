# Verification gates

The CI workflow runs Go vet and race/coverage tests; container build and smoke checks, Trivy and SBOM generation; Helm lint and template and Terraform validation; kind deployment in staging and production-like namespaces, candidate rollout, k6 and rollback; and Compose checks for Nginx, Grafana, Prometheus and collector telemetry.

Evidence artifacts are attached to the workflow run. A configured job is not a passing job. Local scripts require Docker, kind, Helm, kubectl, k6, curl, jq and openssl as appropriate. The load test targets p95 < 200 ms and error rate < 1%; results are specific to the runner environment. No claim is made about zero-downtime under sustained concurrent traffic.

Release gates still include image digest pinning, signed artifacts, a real environment threat model and a deployment-specific secret manager. No production cluster is accessed by CI.
