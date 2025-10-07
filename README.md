# Subscription Service

REST API сервис для управления подписками пользователей.

## Стек технологий

- Go 1.24
- PostgreSQL 15
- Chi Router
- Swaggo для Swagger документации
- golang-migrate для миграций БД
- slog для логирования
- Viper для конфигурации

## Архитектура

Проект следует принципам Clean Architecture:

```
cmd/api/           - Точка входа приложения
internal/
  config/          - Конфигурация
  domain/          - Доменные модели (entities)
  database/        - Подключение к БД
  repository/      - Data Access Layer
  service/         - Business Logic Layer
  handler/         - Presentation Layer (HTTP)
migrations/        - SQL миграции
docs/              - Swagger документация
```

## Быстрый старт

### Локальный запуск

1. Установите зависимости:
```bash
go mod download
```

2. Установите инструменты для разработки:
```bash
make install-tools
```

3. Настройте `config.yaml` или используйте дефолтный

4. Запустите PostgreSQL:
```bash
docker run --name postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=subscriptions -p 5432:5432 -d postgres:15-alpine
```

5. Примените миграции:
```bash
make migrate-up
```

6. Сгенерируйте Swagger документацию:
```bash
make swagger
```

7. Запустите приложение:
```bash
make run
```

Сервис будет доступен на `http://localhost:8080`

Swagger UI: `http://localhost:8080/swagger/index.html`

### Docker Compose

Самый простой способ запустить всё:

```bash
make docker-up
```

Для остановки:

```bash
make docker-down
```

## API Endpoints

### CRUDL операции над подписками

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Получить список подписок (с фильтрами)
- `GET /api/v1/subscriptions/{id}` - Получить подписку по ID
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку

### Подсчет стоимости

- `GET /api/v1/subscriptions/cost` - Подсчитать суммарную стоимость за период

### Примеры запросов

#### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

#### Получение списка подписок

```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&limit=10"
```

#### Подсчет стоимости

```bash
curl "http://localhost:8080/api/v1/subscriptions/cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&start_date=01-2025&end_date=12-2025"
```

## Конфигурация

Конфигурация находится в `config.yaml`. Параметры можно переопределить через переменные окружения.

Пример `config.yaml`:

```yaml
server:
  port: "8080"
  host: "0.0.0.0"

database:
  host: "localhost"
  port: "5432"
  user: "postgres"
  password: "postgres"
  dbname: "subscriptions"
  sslmode: "disable"

log:
  level: "info"
```

## Разработка

### Создание новой миграции

```bash
migrate create -ext sql -dir migrations -seq <migration_name>
```

### Обновление Swagger документации

После изменения комментариев к хендлерам:

```bash
make swagger
```

## Структура БД

### Таблица subscriptions

| Поле | Тип | Описание |
|------|-----|----------|
| id | SERIAL | Primary key |
| service_name | VARCHAR(255) | Название сервиса |
| price | INTEGER | Стоимость в рублях |
| user_id | UUID | ID пользователя |
| start_date | DATE | Дата начала подписки |
| end_date | DATE | Дата окончания (nullable) |
| created_at | TIMESTAMP | Время создания |
| updated_at | TIMESTAMP | Время обновления |

## Тестирование

TODO: Добавить unit и integration тесты

## Логирование

Приложение использует структурированное логирование (slog) в JSON формате.

Уровни логирования: debug, info, warn, error

## Graceful Shutdown

Сервис корректно обрабатывает сигналы SIGINT/SIGTERM и завершает текущие запросы перед остановкой.