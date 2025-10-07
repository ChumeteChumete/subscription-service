.PHONY: run build swagger migrate-up migrate-down docker-up docker-down

# Запуск приложения
run:
	go run cmd/api/main.go

# Сборка бинарника
build:
	go build -o bin/subscription-service cmd/api/main.go

# Генерация swagger документации
swagger:
	swag init -g cmd/api/main.go -o docs

# Применить миграции
migrate-up:
	migrate -path migrations -database "postgresql://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up

# Откатить миграции
migrate-down:
	migrate -path migrations -database "postgresql://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" down

# Запустить через docker-compose
docker-up:
	docker-compose up --build

# Остановить docker-compose
docker-down:
	docker-compose down -v

# Установить зависимости для разработки
install-tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	