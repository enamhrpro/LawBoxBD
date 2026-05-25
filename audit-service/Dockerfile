FROM golang:1.21-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /audit-service ./cmd/main.go

FROM gcr.io/distroless/static-debian12
COPY --from=builder /audit-service /audit-service
EXPOSE 8093
ENTRYPOINT ["/audit-service"]
