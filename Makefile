.PHONY: dev infra build lint test test-coverage clean web-build smoke-test

dev:
	docker compose up --build

infra:
	docker compose up nats redis minio

build:
	go build -o bin/chitra ./cmd/chitra
	go build -o bin/mudra ./cmd/mudra

lint:
	golangci-lint run ./...

test:
	go test -v -race -count=1 ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

clean:
	rm -rf bin/
	docker compose down -v

web-build:
	cd web && npm install && npm run build

smoke-test:
	bash scripts/smoke-test.sh
