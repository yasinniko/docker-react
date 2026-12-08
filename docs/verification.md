# Verification gates

- Go: gofmt, go vet, go test -race -cover ./...
- Container: build image, start with --read-only --cap-drop ALL --security-opt no-new-privileges, request /readyz and /api/info.
- Helm: lint, template, deploy in a disposable cluster, exercise rollout and rollback; capture logs and revisions.
- Terraform: fmt -check -recursive, init -backend=false, validate; plan only with explicit cluster context.
- Observability: generate traffic, confirm Prometheus target is up and Grafana shows non-empty series.
- Load: run k6 smoke profile and preserve raw output, environment and commit SHA.
- Supply chain: scan the image, generate SBOM, pin base image digests, sign published artifacts.

No gate is considered passed solely because configuration exists. Store measured evidence with each release. Do not publish production credentials or state.
