.PHONY: postgres postgres-down build run clean

# Start postgres in the background
postgres:
	docker compose up -d postgres

# Stop postgres
postgres-down:
	docker compose down

# Build the server binary
build:
	go build -o bin/server ./cmd/server

# Run the server directly
run:
	go run ./cmd/server

# Clean built binaries
clean:
	rm -rf bin/
