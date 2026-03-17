# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy module files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and templates
COPY . .

# Build static binary (modernc.org/sqlite is pure Go, no CGO needed)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/server

# Runtime stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary and templates from builder
COPY --from=builder /app/server .
COPY --from=builder /app/templates ./templates

# Directories for persistent data (mounted as volumes in compose)
ENV DB_PATH=/app/data/app.db
ENV DEPLOYED_DIR=/app/deployed

EXPOSE 8080

CMD ["./server"]
