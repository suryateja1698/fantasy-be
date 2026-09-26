# Fantasy Backend (fantasy-be)

This is the backend service for the Fantasy application, written in Go.

## Prerequisites
- Go
- Docker (for PostgreSQL database)

## Getting Started

1. **Start the Database**
   ```bash
   make start
   ```

2. **Run the Server**
   ```bash
   make run
   ```

3. **Database Seeding**
   - Seed admin user: `make seed-admin`
   - Seed dummy data: `make seed-data`
   - Reset database: `make reset-db`

## Building
To build the server binary:
```bash
make build
```