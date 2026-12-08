.PHONY: test run image lint-chart
test:
	go test -race -cover ./...
run:
	go run ./cmd/platform
image:
	docker build -t delivery-platform:dev .
lint-chart:
	helm lint deploy/helm/platform
