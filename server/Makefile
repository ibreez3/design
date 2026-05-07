.PHONY: run build migrate

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

migrate:
	@echo "Run: psql -d design_studio -f migrations/001_init.sql"

tidy:
	go mod tidy
