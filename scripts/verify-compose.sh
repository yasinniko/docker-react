#!/usr/bin/env bash
set -euo pipefail
mkdir -p secrets evidence
chmod 700 secrets
if test -e secrets/grafana_password; then echo 'Refusing to overwrite an existing secret' >&2; exit 1; fi
(umask 022; openssl rand -hex 24 > secrets/grafana_password)
trap 'docker compose logs --no-color platform nginx otel-collector prometheus > evidence/compose.log || true; docker compose down -v || true; rm -f secrets/grafana_password' EXIT
docker compose up -d --build
curl --retry 30 --retry-connrefused --retry-all-errors --retry-delay 2 -fsS http://localhost:8080/api/info | tee evidence/api.json
test "$(curl -s -o /dev/null -w '%{http_code}' http://localhost:8080/metrics)" = 404
curl --retry 30 --retry-connrefused --retry-all-errors --retry-delay 2 -fsS http://localhost:3000/api/health > evidence/grafana.json
for i in {1..30}; do
  curl -fsS http://localhost:8080/api/info >/dev/null
  curl -fsSG http://localhost:9090/api/v1/query --data-urlencode 'query=up{job="platform"}' > evidence/prometheus.json || true
  if jq -e '.data.result[0].value[1]=="1"' evidence/prometheus.json >/dev/null 2>&1 && docker compose logs otel-collector | grep -Eq 'Traces.*(resource spans|spans)|"spans"[[:space:]]*:[[:space:]]*[1-9]'; then
    exit 0
  fi
  sleep 2
done
exit 1
