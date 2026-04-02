FROM golang:1.24.1-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and proto files
COPY main.go ./
COPY checker/proto/ ./checker/proto/
COPY internal/ ./internal/

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o checker-service main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates bash

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/checker-service ./checker

# Expose gRPC port
EXPOSE 50051

CMD ["./checker"]
