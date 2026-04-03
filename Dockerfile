FROM golang:1.26.1-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/service ./cmd/app/

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/service .
COPY migrations/ ./migrations/
COPY web/ ./web/
COPY config.docker.yaml ./config.yaml
EXPOSE 8080
CMD ["./service"]
