package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"subscription-service/internal/domain"

	"github.com/google/uuid"
	sq "github.com/Masterminds/squirrel"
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
func (r *PostgresSubscriptionRepository) Create(ctx context.Context, s *domain.Subscription) error {
	queryBuilder := sq.
		Insert("subscriptions").
		Columns("service_name", "price", "user_id", "start_date", "end_date", "created_at", "updated_at").
		Values(s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate, time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build insert query: %w", err)
	}

	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&s.ID); err != nil {
		return fmt.Errorf("failed to execute insert: %w", err)
	}

	slog.Info("Subscription created", "id", s.ID)
	return nil
}

// GetByID получает подписку по ID
func (r *PostgresSubscriptionRepository) GetByID(ctx context.Context, id int) (*domain.Subscription, error) {
	query, args, err := sq.
		Select("id", "service_name", "price", "user_id", "start_date", "end_date", "created_at", "updated_at").
		From("subscriptions").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	sub := &domain.Subscription{}
	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return sub, nil
}


// List получает список подписок с фильтрами
func (r *PostgresSubscriptionRepository) List(ctx context.Context, filters domain.SubscriptionFilters) ([]*domain.Subscription, error) {
	builder := sq.
		Select("id", "service_name", "price", "user_id", "start_date", "end_date", "created_at", "updated_at").
		From("subscriptions").
		OrderBy("id").
		Limit(uint64(filters.Limit)).
		Offset(uint64(filters.Offset)).
		PlaceholderFormat(sq.Dollar)

	if filters.UserID != nil {
		builder = builder.Where(sq.Eq{"user_id": *filters.UserID})
	}
	if filters.ServiceName != nil {
		builder = builder.Where(sq.Eq{"service_name": *filters.ServiceName})
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var subs []*domain.Subscription
	for rows.Next() {
		var s domain.Subscription
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		subs = append(subs, &s)
	}

	return subs, nil
}

// Update обновляет подписку
func (r *PostgresSubscriptionRepository) Update(ctx context.Context, id int, s *domain.Subscription) error {
	builder := sq.Update("subscriptions").PlaceholderFormat(sq.Dollar)

	if s.ServiceName != "" {
		builder = builder.Set("service_name", s.ServiceName)
	}
	if s.Price != 0 {
		builder = builder.Set("price", s.Price)
	}
	if s.UserID != uuid.Nil {
		builder = builder.Set("user_id", s.UserID)
	}
	if !s.StartDate.IsZero() {
		builder = builder.Set("start_date", s.StartDate)
	}
	builder = builder.Set("end_date", s.EndDate)
	builder = builder.Set("updated_at", time.Now())
	builder = builder.Where(sq.Eq{"id": id})

	query, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build update: %w", err)
	}

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute update: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}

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
		return fmt.Errorf("failed to build delete query: %w", err)
	}

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute delete: %w", err)
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}


// CalculateCost подсчитывает суммарную стоимость подписок за период
func (r *PostgresSubscriptionRepository) CalculateCost(ctx context.Context, filters domain.CostCalculationFilters) (int, error) {
	builder := sq.
		Select(`
			COALESCE(SUM(
				price * GREATEST(
					DATE_PART('month', LEAST($1, COALESCE(end_date, $1)) - GREATEST(start_date, $2)) + 1,
					0
				)
			), 0)
		`).
		From("subscriptions").
		Where(sq.LtOrEq{"start_date": filters.EndDate}).
		Where(sq.Or{
			sq.Expr("end_date IS NULL"),
			sq.GtOrEq{"end_date": filters.StartDate},
		}).
		PlaceholderFormat(sq.Dollar)

	if filters.UserID != nil {
		builder = builder.Where(sq.Eq{"user_id": *filters.UserID})
	}
	if filters.ServiceName != nil {
		builder = builder.Where(sq.Eq{"service_name": *filters.ServiceName})
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	args = append([]interface{}{filters.EndDate, filters.StartDate}, args...)

	var total int
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}

	return total, nil
}

