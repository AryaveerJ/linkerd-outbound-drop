# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git protobuf

# Copy go mod files
COPY go.mod go.sum ./

# Install protoc plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
ENV PATH=$PATH:/root/go/bin

# Copy proto files
COPY protofiles ./protofiles

# Create generated directory and generate Go code from proto
RUN mkdir -p generated && \
    protoc --go_out=generated --go_opt=paths=source_relative \
    --go-grpc_out=generated --go-grpc_opt=paths=source_relative \
    --proto_path=protofiles protofiles/service.proto

# Copy source code
COPY . .

# Download dependencies and tidy
RUN go mod download && go mod tidy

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
    ca-certificates && \
    wget -qO /usr/local/bin/grpc_health_probe https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/v0.4.24/grpc_health_probe-linux-amd64 && \
    chmod +x /usr/local/bin/grpc_health_probe

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/grpc-server-p6-proxy-port .

EXPOSE 9092

CMD ["./grpc-server-p6-proxy-port"]

