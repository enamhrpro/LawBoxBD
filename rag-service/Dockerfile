FROM golang:1.21-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /rag-service ./cmd/main.go

FROM gcr.io/distroless/static-debian12
COPY --from=builder /rag-service /rag-service
EXPOSE 8087
ENTRYPOINT ["/rag-service"]
