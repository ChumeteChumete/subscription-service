package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"subscription-service/internal/domain"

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
func (r *PostgresSubscriptionRepository) Create(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	// Используем QueryRowContext для получения ID созданной записи
	err := r.db.QueryRowContext(
		ctx,
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		time.Now(),
		time.Now(),
	).Scan(&subscription.ID)

	if err != nil {
		slog.Error("Failed to create subscription", "error", err)
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	slog.Info("Subscription created", "id", subscription.ID)
	return nil
}

// GetByID получает подписку по ID
func (r *PostgresSubscriptionRepository) GetByID(ctx context.Context, id int) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	subscription := &domain.Subscription{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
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
	// Динамически строим запрос с WHERE условиями
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions WHERE 1=1`
	args := []interface{}{}
	argPosition := 1

	// Добавляем фильтр по user_id если указан
	if filters.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argPosition)
		args = append(args, *filters.UserID)
		argPosition++
	}

	// Добавляем фильтр по service_name если указан
	if filters.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argPosition)
		args = append(args, *filters.ServiceName)
		argPosition++
	}

	// Добавляем LIMIT и OFFSET для пагинации
	query += fmt.Sprintf(" ORDER BY id LIMIT $%d OFFSET $%d", argPosition, argPosition+1)
	args = append(args, filters.Limit, filters.Offset)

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
	// Динамически строим UPDATE запрос только для переданных полей
	updates := []string{}
	args := []interface{}{}
	argPosition := 1

	if subscription.ServiceName != "" {
		updates = append(updates, fmt.Sprintf("service_name = $%d", argPosition))
		args = append(args, subscription.ServiceName)
		argPosition++
	}

	if subscription.Price != 0 {
		updates = append(updates, fmt.Sprintf("price = $%d", argPosition))
		args = append(args, subscription.Price)
		argPosition++
	}

	if subscription.UserID != uuid.Nil {
		updates = append(updates, fmt.Sprintf("user_id = $%d", argPosition))
		args = append(args, subscription.UserID)
		argPosition++
	}

	if !subscription.StartDate.IsZero() {
		updates = append(updates, fmt.Sprintf("start_date = $%d", argPosition))
		args = append(args, subscription.StartDate)
		argPosition++
	}

	// EndDate может быть nil - это нормально
	updates = append(updates, fmt.Sprintf("end_date = $%d", argPosition))
	args = append(args, subscription.EndDate)
	argPosition++

	// Всегда обновляем updated_at
	updates = append(updates, fmt.Sprintf("updated_at = $%d", argPosition))
	args = append(args, time.Now())
	argPosition++

	// Добавляем ID в конец для WHERE
	args = append(args, id)

	query := fmt.Sprintf("UPDATE subscriptions SET %s WHERE id = $%d", strings.Join(updates, ", "), argPosition)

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
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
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
	// Логика: подписка считается активной в периоде, если:
	// 1. start_date <= period_end
	// 2. end_date IS NULL ИЛИ end_date >= period_start
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE start_date <= $1
		AND (end_date IS NULL OR end_date >= $2)
	`
	args := []interface{}{filters.EndDate, filters.StartDate}
	argPosition := 3

	// Добавляем фильтр по user_id если указан
	if filters.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argPosition)
		args = append(args, *filters.UserID)
		argPosition++
	}

	// Добавляем фильтр по service_name если указан
	if filters.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argPosition)
		args = append(args, *filters.ServiceName)
	}

	var totalCost int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&totalCost)
	if err != nil {
		slog.Error("Failed to calculate cost", "error", err)
		return 0, fmt.Errorf("failed to calculate cost: %w", err)
	}

	slog.Info("Cost calculated", "total_cost", totalCost)
	return totalCost, nil
}
