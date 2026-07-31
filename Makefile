.PHONY: build test up down clean setup study report

build:
	go build ./...

test:
	go vet ./... && go test ./...

up:
	finch compose up -d --wait || docker compose up -d --wait

down:
	finch compose down || docker compose down

clean:
	finch compose down -v || docker compose down -v
	rm -rf data

setup: build
	go run ./cmd/pglimits setup

study: build
	./scripts/run_all.sh

report: build
	go run ./cmd/pglimits report
