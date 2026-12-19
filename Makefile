include .env
.PHONY: up down test migrate-create migrate-up migrate-down migrate-force migrate-version proto sqlc


up:
	docker compose up --wait

down:
	docker compose down

run-%:
	go build -o bin/$* ./cmd/$*
	exec bin/$*

test:
	go test ./...

migrate-create:
	@if [[ -z "${service}" || -z "${name}" ]]; then \
		echo "Usage: migrate-create service=<service name> name=<migration name>";\
		exit 1;\
	fi
	@migrate create -ext sql -dir internal/${service}/postgres/migrations -seq ${name}

migrate-up:
	@if [ -z "${service}" ]; then\
		echo "Usage: migrate-up service=<service name>";\
		exit 1; \
	fi
	@migrate -path internal/${service}/postgres/migrations -database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${POSTGRES_PORT}/${service}?sslmode=disable up

migrate-down:
	@if [ -z "${service}" ]; then\
		echo "Usage: migrate-up service=<service name>";\
		exit 1; \
	fi
	@migrate -path internal/${service}/postgres/migrations -database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${POSTGRES_PORT}/${service}?sslmode=disable down

migrate-force:
	@if [[ -z "${service}" || -z "${v}" ]]; then\
		echo "Usage: migrate-up service=<service name> v=<version>";\
		exit 1; \
	fi
	@migrate -path internal/${service}/postgres/migrations -database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${POSTGRES_PORT}/${service}?sslmode=disable force ${v}

migrate-version:
	@if [ -z "${service}" ]; then\
		echo "Usage: migrate-up service=<service name>";\
		exit 1; \
	fi
	@migrate -path internal/${service}/postgres/migrations -database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${POSTGRES_PORT}/${service}?sslmode=disable version

proto:
	buf lint
	buf generate

sqlc:
	sqlc generate