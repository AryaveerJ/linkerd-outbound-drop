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
RUN CGO_ENABLED=0 GOOS=linux go build -o http-server-p2-proxy-port ./main.go

# Runtime stage
FROM alpine:latest

# Install network utilities for debugging
RUN apk add --no-cache \
    curl \
    netcat-openbsd \
    iputils \
    tcpdump \
    ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/http-server-p2-proxy-port .

EXPOSE 8082

CMD ["./http-server-p2-proxy-port"]

