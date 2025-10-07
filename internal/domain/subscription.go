package domain

import (
	"time"

	"github.com/google/uuid"
)

// Subscription представляет подписку пользователя на сервис
type Subscription struct {
	ID          int       `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"` // цена в рублях (без копеек)
	UserID      uuid.UUID `json:"user_id"`
	StartDate   time.Time `json:"start_date"` // храним как Date, но в БД Date
	EndDate     *time.Time `json:"end_date,omitempty"` // может быть nil (опционально)
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateSubscriptionRequest - DTO (Data Transfer Object) для создания подписки
type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name" validate:"required"`
	Price       int    `json:"price" validate:"required,gte=0"` // цена >= 0
	UserID      string `json:"user_id" validate:"required,uuid"` // валидируем как UUID
	StartDate   string `json:"start_date" validate:"required"` // формат "MM-YYYY"
	EndDate     string `json:"end_date,omitempty"` // опционально, формат "MM-YYYY"
}

// UpdateSubscriptionRequest - DTO для обновления подписки
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty" validate:"omitempty,gte=0"`
	UserID      *string `json:"user_id,omitempty" validate:"omitempty,uuid"`
	StartDate   *string `json:"start_date,omitempty"` // формат "MM-YYYY"
	EndDate     *string `json:"end_date,omitempty"` // формат "MM-YYYY"
}

// SubscriptionFilters - фильтры для получения списка подписок
type SubscriptionFilters struct {
	UserID      *uuid.UUID // фильтр по пользователю
	ServiceName *string    // фильтр по названию сервиса
	Limit       int        // лимит записей
	Offset      int        // смещение для пагинации
}

// CostCalculationFilters - фильтры для подсчета стоимости
type CostCalculationFilters struct {
	UserID      *uuid.UUID // фильтр по пользователю
	ServiceName *string    // фильтр по названию сервиса
	StartDate   time.Time  // начало периода
	EndDate     time.Time  // конец периода
}

// CostCalculationResponse - ответ с подсчетом стоимости
type CostCalculationResponse struct {
	TotalCost int `json:"total_cost"` // суммарная стоимость в рублях
}
