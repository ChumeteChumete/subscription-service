package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"subscription-service/internal/domain"
	"subscription-service/internal/repository"

	"github.com/google/uuid"
)

// SubscriptionService - сервис для работы с подписками
type SubscriptionService struct {
	repo repository.SubscriptionRepository
}

// NewSubscriptionService - конструктор сервиса
func NewSubscriptionService(repo repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

// Create создает новую подписку
// Преобразует DTO в доменную модель и валидирует данные
func (s *SubscriptionService) Create(ctx context.Context, req domain.CreateSubscriptionRequest) (*domain.Subscription, error) {
	// Парсим UUID пользователя
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		slog.Error("Invalid user_id format", "error", err, "user_id", req.UserID)
		return nil, fmt.Errorf("invalid user_id format: %w", err)
	}

	// Парсим дату начала в формате "MM-YYYY"
	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		slog.Error("Invalid start_date format", "error", err, "start_date", req.StartDate)
		return nil, fmt.Errorf("invalid start_date format (expected MM-YYYY): %w", err)
	}

	// Парсим дату окончания если указана
	var endDate *time.Time
	if req.EndDate != "" {
		parsed, err := parseMonthYear(req.EndDate)
		if err != nil {
			slog.Error("Invalid end_date format", "error", err, "end_date", req.EndDate)
			return nil, fmt.Errorf("invalid end_date format (expected MM-YYYY): %w", err)
		}
		endDate = &parsed
	}

	// Создаем доменную модель
	subscription := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	// Сохраняем в БД
	if err := s.repo.Create(ctx, subscription); err != nil {
		return nil, err
	}

	return subscription, nil
}

// GetByID получает подписку по ID
func (s *SubscriptionService) GetByID(ctx context.Context, id int) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

// List получает список подписок с фильтрами
func (s *SubscriptionService) List(ctx context.Context, filters domain.SubscriptionFilters) ([]*domain.Subscription, error) {
	// Устанавливаем дефолтные значения для пагинации
	if filters.Limit <= 0 {
		filters.Limit = 10 // дефолт 10 записей
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	return s.repo.List(ctx, filters)
}

// Update обновляет подписку
func (s *SubscriptionService) Update(ctx context.Context, id int, req domain.UpdateSubscriptionRequest) (*domain.Subscription, error) {
	// Сначала проверяем, что подписка существует
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Обновляем только те поля, которые переданы
	if req.ServiceName != nil {
		existing.ServiceName = *req.ServiceName
	}

	if req.Price != nil {
		existing.Price = *req.Price
	}

	if req.UserID != nil {
		userID, err := uuid.Parse(*req.UserID)
		if err != nil {
			slog.Error("Invalid user_id format", "error", err, "user_id", *req.UserID)
			return nil, fmt.Errorf("invalid user_id format: %w", err)
		}
		existing.UserID = userID
	}

	if req.StartDate != nil {
		startDate, err := parseMonthYear(*req.StartDate)
		if err != nil {
			slog.Error("Invalid start_date format", "error", err, "start_date", *req.StartDate)
			return nil, fmt.Errorf("invalid start_date format (expected MM-YYYY): %w", err)
		}
		existing.StartDate = startDate
	}

	if req.EndDate != nil {
		if *req.EndDate == "" {
			// Пустая строка = убираем end_date
			existing.EndDate = nil
		} else {
			endDate, err := parseMonthYear(*req.EndDate)
			if err != nil {
				slog.Error("Invalid end_date format", "error", err, "end_date", *req.EndDate)
				return nil, fmt.Errorf("invalid end_date format (expected MM-YYYY): %w", err)
			}
			existing.EndDate = &endDate
		}
	}

	// Обновляем в БД
	if err := s.repo.Update(ctx, id, existing); err != nil {
		return nil, err
	}

	// Получаем обновленную запись
	return s.repo.GetByID(ctx, id)
}

// Delete удаляет подписку
func (s *SubscriptionService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

// CalculateCost подсчитывает стоимость подписок за период
func (s *SubscriptionService) CalculateCost(ctx context.Context, filters domain.CostCalculationFilters) (int, error) {
	return s.repo.CalculateCost(ctx, filters)
}

// parseMonthYear парсит строку формата "MM-YYYY" в time.Time
// Устанавливает день = 1 (первое число месяца)
func parseMonthYear(dateStr string) (time.Time, error) {
	// Формат: "MM-YYYY" -> "01-MM-YYYY"
	parsed, err := time.Parse("01-02-2006", "01-"+dateStr)
	if err != nil {
		return time.Time{}, err
	}
	return parsed, nil
}
