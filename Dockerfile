# Многоступенчатая сборка
FROM golang:1.24 AS builder

WORKDIR /build

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Устанавливаем swag для генерации документации
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Копируем весь код
COPY . .

# Генерируем Swagger документацию
RUN swag init -g cmd/api/main.go -o docs

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd/api

# Финальный легкий образ
FROM debian:bookworm-slim

WORKDIR /app

# Копируем из builder
COPY --from=builder /build/main .
COPY --from=builder /build/migrations ./migrations
COPY --from=builder /build/config.yaml ./config.yaml
COPY --from=builder /build/docs ./docs

EXPOSE 8080

CMD ["./main"]