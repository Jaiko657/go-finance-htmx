DATABASE_URL ?= postgres://localhost:5432/finance?sslmode=disable
MIGRATIONS_PATH = file://migrations

.PHONY: migrate-up migrate-down migrate-create
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose up
migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose down
migrate-create:
	@name=$$(echo $(name) | tr ' ' '_'); \
	migrate create -path migrations -ext sql -seq -digits 6 "$$name"
