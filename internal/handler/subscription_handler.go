package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"subscription-service/internal/domain"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

// SubscriptionHandler - обработчик HTTP запросов для подписок
type SubscriptionHandler struct {
	service  *service.SubscriptionService
	validate *validator.Validate
}

// NewSubscriptionHandler - конструктор хендлера
func NewSubscriptionHandler(service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		service:  service,
		validate: validator.New(), // валидатор для проверки входных данных
	}
}

// ErrorResponse - ошибка
type ErrorResponse struct {
	Error string `json:"error"`
}

// respondWithError - вспомогательная функция для отправки ошибок
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, ErrorResponse{Error: message})
}

// respondWithJSON - вспомогательная функция для отправки JSON ответа
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed to marshal response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateSubscriptionRequest

	// Декодируем JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode request", "error", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Валидируем входные данные
	if err := h.validate.Struct(req); err != nil {
		slog.Error("Validation failed", "error", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Вызываем сервис
	subscription, err := h.service.Create(r.Context(), req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Возвращаем созданную подписку
	respondWithJSON(w, http.StatusCreated, subscription)
}

func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL параметра
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid subscription ID")
		return
	}

	// Вызываем сервис
	subscription, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, subscription)
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	// Парсим query параметры
	filters := domain.SubscriptionFilters{}

	// user_id фильтр
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid user_id format")
			return
		}
		filters.UserID = &userID
	}

	// service_name фильтр
	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		filters.ServiceName = &serviceName
	}

	// limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 0 {
			respondWithError(w, http.StatusBadRequest, "Invalid limit parameter")
			return
		}
		filters.Limit = limit
	} else {
		filters.Limit = 10 // дефолт
	}

	// offset
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			respondWithError(w, http.StatusBadRequest, "Invalid offset parameter")
			return
		}
		filters.Offset = offset
	}

	// Вызываем сервис
	subscriptions, err := h.service.List(r.Context(), filters)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, subscriptions)
}

func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid subscription ID")
		return
	}

	// Декодируем тело запроса
	var req domain.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Failed to decode request", "error", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Валидируем
	if err := h.validate.Struct(req); err != nil {
		slog.Error("Validation failed", "error", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Вызываем сервис
	subscription, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, subscription)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid subscription ID")
		return
	}

	// Вызываем сервис
	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 204 No Content при успешном удалении
	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) CalculateCost(w http.ResponseWriter, r *http.Request) {
	filters := domain.CostCalculationFilters{}

	// user_id фильтр (опционально)
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid user_id format")
			return
		}
		filters.UserID = &userID
	}

	// service_name фильтр (опционально)
	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		filters.ServiceName = &serviceName
	}

	// start_date (обязательно)
	startDateStr := r.URL.Query().Get("start_date")
	if startDateStr == "" {
		respondWithError(w, http.StatusBadRequest, "start_date is required (format: MM-YYYY)")
		return
	}
	startDate, err := time.Parse("01-02-2006", "01-"+startDateStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid start_date format (expected MM-YYYY)")
		return
	}
	filters.StartDate = startDate

	// end_date (обязательно)
	endDateStr := r.URL.Query().Get("end_date")
	if endDateStr == "" {
		respondWithError(w, http.StatusBadRequest, "end_date is required (format: MM-YYYY)")
		return
	}
	endDate, err := time.Parse("01-02-2006", "01-"+endDateStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid end_date format (expected MM-YYYY)")
		return
	}
	filters.EndDate = endDate

	// Вызываем сервис
	totalCost, err := h.service.CalculateCost(r.Context(), filters)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := domain.CostCalculationResponse{
		TotalCost: totalCost,
	}

	respondWithJSON(w, http.StatusOK, response)
}
