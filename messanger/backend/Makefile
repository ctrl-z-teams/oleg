.PHONY: proto build run docker-up docker-down migrate-up migrate-down clean

# Generate protobuf code
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/messenger.proto

# Build the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Start PostgreSQL with docker-compose
docker-up:
	docker-compose up -d

# Stop docker-compose
docker-down:
	docker-compose down

# Run migrations up
migrate-up:
	@for file in migrations/*.up.sql; do \
		echo "Running $$file..."; \
		PGPASSWORD=messenger_pass psql -h localhost -U messenger -d messenger -f $$file; \
	done

# Run migrations down
migrate-down:
	@for file in migrations/*.down.sql; do \
		echo "Running $$file..."; \
		PGPASSWORD=messenger_pass psql -h localhost -U messenger -d messenger -f $$file; \
	done

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f proto/*.pb.go

# Install dependencies
deps:
	go mod download
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-cover:
	go test -v -cover ./...

# Generate coverage report
coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run integration tests
test-integration:
	@echo "Starting server and running integration tests..."
	@./test_api.sh
