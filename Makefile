-include .env
export DATABASE_URL

.PHONY: service-run test migrate-version migrate-up migrate-down

service-run:
	@go run ./todoList

test:
	go test ./...

migrate-version:
	@migrate -path ./migrations -database "$(MIGRATE_DATABASE_URL)" version

migrate-up:
	@migrate -path ./migrations -database "$(MIGRATE_DATABASE_URL)" up 1

migrate-down:
	@migrate -path ./migrations -database "$(MIGRATE_DATABASE_URL)" down 1