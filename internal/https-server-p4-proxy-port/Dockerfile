# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod ./
COPY go.sum* ./
RUN go mod download && go mod tidy

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o https-server-p4-proxy-port ./main.go

# Runtime stage
FROM alpine:latest

# Install network utilities for debugging
RUN apk add --no-cache \
    curl \
    netcat-openbsd \
    iputils \
    tcpdump \
    ca-certificates \
    openssl

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/https-server-p4-proxy-port .
COPY --from=builder /build/certs ./certs

EXPOSE 8444

CMD ["./https-server-p4-proxy-port"]

