#!/usr/bin/env bash
set -euo pipefail
mkdir -p evidence
trap 'kubectl get pods -A > evidence/pods.txt || true; helm history delivery-platform -n production-like > evidence/history.txt || true' EXIT
docker build --build-arg VERSION=baseline -t delivery-platform:baseline .
docker build --build-arg VERSION=candidate -t delivery-platform:candidate .
kind load docker-image delivery-platform:baseline delivery-platform:candidate --name delivery-test
helm upgrade --install delivery-platform deploy/helm/platform -n staging --create-namespace --atomic -f deploy/helm/platform/values-staging.yaml --set image.tag=baseline
helm upgrade --install delivery-platform deploy/helm/platform -n production-like --create-namespace --atomic -f deploy/helm/platform/values-production-like.yaml --set image.tag=baseline
helm upgrade delivery-platform deploy/helm/platform -n production-like --atomic -f deploy/helm/platform/values-production-like.yaml --set image.tag=candidate
kubectl -n production-like rollout status deployment/delivery-platform --timeout=120s
kubectl -n production-like port-forward svc/delivery-platform 8080:80 > evidence/port-forward.txt 2>&1 &
pf=$!
trap 'kill "$pf" 2>/dev/null || true; kubectl get pods -A > evidence/pods.txt || true; helm history delivery-platform -n production-like > evidence/history.txt || true' EXIT
curl --retry 15 --retry-connrefused --retry-delay 1 -fsS http://localhost:8080/api/info | tee evidence/candidate.json
grep -q candidate evidence/candidate.json
k6 run --summary-export evidence/k6.json tests/load/smoke.js
kill "$pf" || true
wait "$pf" 2>/dev/null || true
helm rollback delivery-platform 1 -n production-like --wait --timeout 120s
kubectl -n production-like rollout status deployment/delivery-platform --timeout=120s
kubectl -n production-like port-forward svc/delivery-platform 8080:80 > evidence/rollback-forward.txt 2>&1 &
pf=$!
curl --retry 15 --retry-connrefused --retry-delay 1 -fsS http://localhost:8080/api/info | tee evidence/rollback.json
grep -q baseline evidence/rollback.json
