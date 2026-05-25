# ── Build stage ────────────────────────────────────────────────────────────────
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w -extldflags '-static'" \
    -o /out/document-service ./cmd/main.go

# ── Runtime stage ──────────────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /out/document-service .
COPY --from=builder /app/migrations ./migrations

# Uploads dir — always back this with a named volume in compose/k8s
RUN mkdir -p /app/uploads && chown appuser:appgroup /app/uploads

USER appuser

VOLUME ["/app/uploads"]

EXPOSE 8084

HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8084/health 2>/dev/null || exit 1

ENTRYPOINT ["./document-service"]
