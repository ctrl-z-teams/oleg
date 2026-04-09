FROM golang:1.24.1-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git protobuf

# Install protoc plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and proto files
COPY checker.proto ./
COPY main.go ./
COPY internal/ ./internal/

# Generate protobuf Go files
RUN PATH="$(go env GOPATH)/bin:${PATH}" protoc \
    --go_out=. --go_opt=module=checker \
    --go-grpc_out=. --go-grpc_opt=module=checker \
    checker.proto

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
