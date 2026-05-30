.PHONY: build run-scheduler run-worker docker-up docker-down swag migrate clean test deps

BINARY_SCHEDULER=bin/scheduler
BINARY_WORKER=bin/worker

build:
	go build -o $(BINARY_SCHEDULER) ./cmd/scheduler
	go build -o $(BINARY_WORKER) ./cmd/worker

run-scheduler: build
	./$(BINARY_SCHEDULER)

run-worker: build
	./$(BINARY_WORKER) --id worker-1

docker-up:
	docker compose up -d

docker-down:
	docker compose down

swag:
	swag init -g cmd/scheduler/main.go -o docs

migrate:
	go run ./cmd/migrate/main.go

clean:
	rm -rf bin/ docs/

test:
	go test ./...

deps:
	go mod tidy
