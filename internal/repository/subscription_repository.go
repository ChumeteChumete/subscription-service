package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"subscription-service/internal/domain"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

// Ошибки репозитория
var (
	ErrNotFound = errors.New("subscription not found")
)

// SubscriptionRepository - интерфейс для работы с подписками
type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *domain.Subscription) error
	GetByID(ctx context.Context, id int) (*domain.Subscription, error)
	List(ctx context.Context, filters domain.SubscriptionFilters) ([]*domain.Subscription, error)
	Update(ctx context.Context, id int, subscription *domain.Subscription) error
	Delete(ctx context.Context, id int) error
	CalculateCost(ctx context.Context, filters domain.CostCalculationFilters) (int, error)
}

// PostgresSubscriptionRepository - реализация репозитория для PostgreSQL
type PostgresSubscriptionRepository struct {
	db *sql.DB
}

// NewPostgresSubscriptionRepository - конструктор репозитория
func NewPostgresSubscriptionRepository(db *sql.DB) *PostgresSubscriptionRepository {
	return &PostgresSubscriptionRepository{db: db}
}

// Create создает новую подписку
// Использую squirrel для построения SQL запроса
func (r *PostgresSubscriptionRepository) Create(ctx context.Context, subscription *domain.Subscription) error {
	queryBuilder := sq.
		Insert("subscriptions").
		Columns("service_name", "price", "user_id", "start_date", "end_date", "created_at", "updated_at").
		Values(subscription.ServiceName, subscription.Price, subscription.UserID, subscription.StartDate, subscription.EndDate, time.Now(), time.Now()).
		Suffix("RETURNING id"). // Возвращаем ID созданной записи
		PlaceholderFormat(sq.Dollar)

	// ToSql() генерирует SQL запрос и аргументы
	query, args, err := queryBuilder.ToSql()
	if err != nil {
		slog.Error("Failed to build insert query", "error", err)
		return fmt.Errorf("failed to build insert query: %w", err)
	}

	// Выполняем запрос и получаем ID
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&subscription.ID)
	if err != nil {
		slog.Error("Failed to create subscription", "error", err)
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	slog.Info("Subscription created", "id", subscription.ID)
	return nil
}

// GetByID получает подписку по ID
func (r *PostgresSubscriptionRepository) GetByID(ctx context.Context, id int) (*domain.Subscription, error) {
	query, args, err := sq.
		Select("id", "service_name", "price", "user_id", "start_date", "end_date", "created_at", "updated_at").
		From("subscriptions").
		Where(sq.Eq{"id": id}). // sq.Eq - это map[string]interface{}, генерирует WHERE id = $1
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		slog.Error("Failed to build select query", "error", err)
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	subscription := &domain.Subscription{}
	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		slog.Error("Failed to get subscription", "error", err, "id", id)
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	slog.Info("Subscription retrieved", "id", id)
	return subscription, nil
}

// List получает список подписок с фильтрами
func (r *PostgresSubscriptionRepository) List(ctx context.Context, filters domain.SubscriptionFilters) ([]*domain.Subscription, error) {
	// Начинаем строить запрос
	builder := sq.
		Select("id", "service_name", "price", "user_id", "start_date", "end_date", "created_at", "updated_at").
		From("subscriptions").
		OrderBy("id"). // Сортируем для предсказуемого порядка
		Limit(uint64(filters.Limit)).   // Пагинация - лимит записей
		Offset(uint64(filters.Offset)). // Пагинация - смещение
		PlaceholderFormat(sq.Dollar)

	// Добавляем фильтры только если они указаны
	if filters.UserID != nil {
		builder = builder.Where(sq.Eq{"user_id": *filters.UserID})
	}
	if filters.ServiceName != nil {
		builder = builder.Where(sq.Eq{"service_name": *filters.ServiceName})
	}

	query, args, err := builder.ToSql()
	if err != nil {
		slog.Error("Failed to build list query", "error", err)
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		slog.Error("Failed to list subscriptions", "error", err)
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	// Сканируем результаты в слайс
	subscriptions := []*domain.Subscription{}
	for rows.Next() {
		subscription := &domain.Subscription{}
		err := rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID,
			&subscription.StartDate,
			&subscription.EndDate,
			&subscription.CreatedAt,
			&subscription.UpdatedAt,
		)
		if err != nil {
			slog.Error("Failed to scan subscription", "error", err)
			return nil, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, subscription)
	}

	slog.Info("Subscriptions listed", "count", len(subscriptions))
	return subscriptions, nil
}

// Update обновляет подписку
func (r *PostgresSubscriptionRepository) Update(ctx context.Context, id int, subscription *domain.Subscription) error {
	// Создаем builder для UPDATE
	builder := sq.Update("subscriptions").PlaceholderFormat(sq.Dollar)

	// Добавляем только те поля, которые нужно обновить
	if subscription.ServiceName != "" {
		builder = builder.Set("service_name", subscription.ServiceName)
	}
	if subscription.Price != 0 {
		builder = builder.Set("price", subscription.Price)
	}
	if subscription.UserID != uuid.Nil {
		builder = builder.Set("user_id", subscription.UserID)
	}
	if !subscription.StartDate.IsZero() {
		builder = builder.Set("start_date", subscription.StartDate)
	}

	// EndDate может быть nil
	builder = builder.Set("end_date", subscription.EndDate)

	// Всегда обновляем updated_at
	builder = builder.Set("updated_at", time.Now())

	// Добавляем WHERE условие
	builder = builder.Where(sq.Eq{"id": id})

	query, args, err := builder.ToSql()
	if err != nil {
		slog.Error("Failed to build update query", "error", err, "id", id)
		return fmt.Errorf("failed to build update query: %w", err)
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		slog.Error("Failed to update subscription", "error", err, "id", id)
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	// Проверяем, что запись была обновлена
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	slog.Info("Subscription updated", "id", id)
	return nil
}

// Delete удаляет подписку
func (r *PostgresSubscriptionRepository) Delete(ctx context.Context, id int) error {
	query, args, err := sq.
		Delete("subscriptions").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		slog.Error("Failed to build delete query", "error", err, "id", id)
		return fmt.Errorf("failed to build delete query: %w", err)
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		slog.Error("Failed to delete subscription", "error", err, "id", id)
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	// Проверяем, что запись была удалена
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	slog.Info("Subscription deleted", "id", id)
	return nil
}

// CalculateCost подсчитывает суммарную стоимость подписок за период
func (r *PostgresSubscriptionRepository) CalculateCost(ctx context.Context, filters domain.CostCalculationFilters) (int, error) {
	// Логика расчета:
	// 1. Находим пересечение периода подписки с запрошенным периодом
	// 2. Считаем количество месяцев в этом пересечении
	// 3. Умножаем price на количество месяцев
	// 4. Суммируем для всех подписок
	
	// LEAST(end_date, period_end) - берем меньшую дату (конец пересечения)
	// GREATEST(start_date, period_start) - берем большую дату (начало пересечения)
	// AGE(...) - вычисляет интервал между датами
	// EXTRACT(year FROM age) * 12 + EXTRACT(month FROM age) + 1 - количество месяцев
	
	builder := sq.
		Select(`
			COALESCE(
				SUM(
					price * GREATEST(
						EXTRACT(year FROM AGE(
							LEAST(COALESCE(end_date, ?), ?),
							GREATEST(start_date, ?)
						))::INTEGER * 12 + 
						EXTRACT(month FROM AGE(
							LEAST(COALESCE(end_date, ?), ?),
							GREATEST(start_date, ?)
						))::INTEGER + 1,
						0
					)
				),
				0
			) as total_cost
		`).
		From("subscriptions").
		// Подписка активна в периоде если:
		// 1. Началась до или во время конца периода
		Where(sq.LtOrEq{"start_date": filters.EndDate}).
		// 2. Не закончилась или закончилась после начала периода
		Where(sq.Or{
			sq.Expr("end_date IS NULL"),
			sq.GtOrEq{"end_date": filters.StartDate},
		}).
		PlaceholderFormat(sq.Dollar)

	// Добавляем фильтры если указаны
	if filters.UserID != nil {
		builder = builder.Where(sq.Eq{"user_id": *filters.UserID})
	}
	if filters.ServiceName != nil {
		builder = builder.Where(sq.Eq{"service_name": *filters.ServiceName})
	}

	// Строим запрос
	query, args, err := builder.ToSql()
	if err != nil {
		slog.Error("Failed to build cost calculation query", "error", err)
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	// Заменяем плейсхолдеры на реальные значения
	// В SELECT у нас 6 плейсхолдеров (?, ?, ?, ?, ?, ?)
	// Все они ссылаются на filters.EndDate и filters.StartDate
	dateArgs := []interface{}{
		filters.EndDate,   // ? для COALESCE(end_date, ?)
		filters.EndDate,   // ? для LEAST(..., ?)
		filters.StartDate, // ? для GREATEST(..., ?)
		filters.EndDate,   // ? для второго COALESCE(end_date, ?)
		filters.EndDate,   // ? для второго LEAST(..., ?)
		filters.StartDate, // ? для второго GREATEST(..., ?)
	}
	
	// Объединяем с аргументами от WHERE условий
	finalArgs := append(dateArgs, args...)

	var totalCost int
	err = r.db.QueryRowContext(ctx, query, finalArgs...).Scan(&totalCost)
	if err != nil {
		slog.Error("Failed to calculate cost", "error", err)
		return 0, fmt.Errorf("failed to calculate cost: %w", err)
	}

	slog.Info("Cost calculated", "total_cost", totalCost, "period_start", filters.StartDate, "period_end", filters.EndDate)
	return totalCost, nil
}
