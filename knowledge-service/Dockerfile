FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /knowledge-service ./cmd/main.go

# debian-slim (not distroless) so pdftotext is available for PDF extraction
FROM debian:bookworm-slim
RUN apt-get update && \
    apt-get install -y --no-install-recommends poppler-utils ca-certificates && \
    rm -rf /var/lib/apt/lists/*
COPY --from=builder /knowledge-service /knowledge-service
EXPOSE 8086
ENTRYPOINT ["/knowledge-service"]
