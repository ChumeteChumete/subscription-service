package handler

import (
	"time"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewRouter создает и настраивает роутер с middleware
func NewRouter(subscriptionHandler *SubscriptionHandler) *chi.Mux {
	r := chi.NewRouter()
	
	// RequestID добавляет уникальный ID к каждому запросу (для логов)
	r.Use(middleware.RequestID)
	
	// RealIP получает реальный IP клиента (если за прокси)
	r.Use(middleware.RealIP)
	
	// Logger логирует каждый HTTP запрос
	r.Use(middleware.Logger)
	
	// Recoverer восстанавливает приложение после паники
	r.Use(middleware.Recoverer)
	
	// Timeout ограничивает время обработки запроса
	r.Use(middleware.Timeout(60 * time.Second))

	// Swagger документация
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// API руты
	r.Route("/api/v1", func(r chi.Router) {
		// CRUDL для подписок
		r.Post("/subscriptions", subscriptionHandler.Create)
		r.Get("/subscriptions", subscriptionHandler.List)
		r.Get("/subscriptions/{id}", subscriptionHandler.GetByID)
		r.Put("/subscriptions/{id}", subscriptionHandler.Update)
		r.Delete("/subscriptions/{id}", subscriptionHandler.Delete)
		
		// Подсчет стоимости
		r.Get("/subscriptions/cost", subscriptionHandler.CalculateCost)
	})

	// Health check endpoint (проверка что сервис жив)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return r
}
