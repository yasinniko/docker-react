.PHONY: migrate test build up down

migrate:
	for f in migrations/*.sql; do \
		echo "Applying $$f..."; \
		PGPASSWORD=cms_dev_secret psql -h localhost -U cms -d collateral_cms -f "$$f"; \
	done

test:
	go test ./...

build:
	go build ./...

up:
	docker compose up -d --build

down:
	docker compose down -v
