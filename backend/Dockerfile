# ---- Builder stage ----
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o server ./cmd/server/main.go

# ---- Runtime stage (minimal Alpine) ----
FROM alpine:3.19

WORKDIR /app

# Install CA certificates for HTTPS calls to СБИС
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/server .

# Copy .env if present (optional; prefer environment variables in production)
COPY --from=builder /app/.env* ./

EXPOSE 8080

CMD ["./server"]
