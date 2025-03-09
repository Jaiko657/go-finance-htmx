DATABASE_URL ?= postgres://localhost:5432/finance?sslmode=disable
MIGRATIONS_PATH = file://migrations

.PHONY: build run seed migrate-up migrate-down migrate-create
build:
	go build -o bin/server ./cmd/server
run: build
	./bin/server
seed:
	go run ./cmd/seed
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose up
migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose down
migrate-create:
	@name=$$(echo $(name) | tr ' ' '_'); \
	migrate create -path migrations -ext sql -seq -digits 6 "$$name"
docker-up:
	docker compose up -d
docker-down:
	docker compose down
docker-build:
	docker compose build
test:
	go test ./...
