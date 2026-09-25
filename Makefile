.PHONY: postgres postgres-down build run clean seed-admin seed-data reset-db

# Start postgres in the background
start:
	docker compose up -d postgres

# Stop postgres
postgres-down:
	docker compose down

# Build the server binary
build:
	go build -o ./app ./cmd/server

# Run the server directly
run:
	go run ./cmd/server

# Clean built binaries
clean:
	rm -rf bin/

# Seed admin user
seed-admin:
	go run ./cmd/seed

# Seed database with dummy data
seed-data:
	go run ./cmd/seeder

# Reset database by dropping all tables
reset-db:
	docker exec fantasy_postgres psql -U postgres -d fantasy_db -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
