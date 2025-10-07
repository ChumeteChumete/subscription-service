# Многоступенчатая сборка
FROM golang:1.24 AS builder

WORKDIR /build

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd/api

# Финальный легкий образ
FROM debian:bookworm-slim

WORKDIR /app

# Копируем из builder
COPY --from=builder /build/main .
COPY --from=builder /build/migrations ./migrations
COPY --from=builder /build/config.yaml ./config.yaml

EXPOSE 8080

CMD ["./main"]
