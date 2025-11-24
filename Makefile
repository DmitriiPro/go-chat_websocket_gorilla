postgres_init:
	docker-compose -f docker-compose.yml up -d

postgres_stop:
	docker-compose -f docker-compose.yml stop

postgres_down:
	docker-compose -f docker-compose.yml down

postgres:
	docker exec -it postgres psql -U postgres

postgres_createdb:
	docker exec -it postgres createdb -U postgres go-chat

postgres_dropdb:
	docker exec -it postgres dropdb -U postgres go-chat

run:
	 go run cmd/main.go

migrate_up:
	migrate -path db/migrations -database "postgres://postgres:password@localhost:5433/go-chat?sslmode=disable" -verbose up

migrate_down:
	migrate -path db/migrations -database "postgres://postgres:password@localhost:5433/go-chat?sslmode=disable" -verbose down

.PHONY: postgres_init postgres_stop postgres_down postgres postgres_createdb postgres_dropdb migrate_up migrate_down