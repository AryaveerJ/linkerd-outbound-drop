# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git protobuf protoc-gen-go

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy proto files
COPY protofiles ./protofiles

# Generate Go code from proto
RUN protoc --go_out=generated --go_opt=paths=source_relative \
    --go-grpc_out=generated --go-grpc_opt=paths=source_relative \
    --proto_path=protofiles protofiles/service.proto

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o grpc-server-p6-proxy-port ./main.go

# Runtime stage
FROM alpine:latest

# Install network utilities for debugging
RUN apk add --no-cache \
    curl \
    netcat-openbsd \
    iputils \
    tcpdump \
    ca-certificates \
    grpc_health_probe

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/grpc-server-p6-proxy-port .

EXPOSE 9092

CMD ["./grpc-server-p6-proxy-port"]

