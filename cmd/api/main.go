package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"subscription-service/internal/config"
	"subscription-service/internal/database"
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"

	_ "subscription-service/docs" // для swagger
)

// @title Subscription Service API
// @version 1.0
// @description REST API for managing user subscriptions
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// 1. Загружаем конфигурацию
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Настраиваем логгер
	setupLogger(cfg.Log.Level)
	slog.Info("Starting subscription service")

	// 3. Подключаемся к БД
	db, err := database.NewPostgresDB(cfg.GetDSN())
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		log.Fatal(err)
	}
	defer db.Close()
	slog.Info("Connected to database")

	// 4. Запускаем миграции
	if err := database.RunMigrations(db, "./migrations"); err != nil {
		slog.Error("Failed to run migrations", "error", err)
		log.Fatal(err)
	}

	// 5. Инициализируем слои приложения
	subscriptionRepo := repository.NewPostgresSubscriptionRepository(db)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService)

	// 6. Создаем роутер
	router := handler.NewRouter(subscriptionHandler)

	// 7. Настраиваем HTTP сервер
	srv := &http.Server{
		Addr:         cfg.Server.Host + ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 8. Запускаем сервер в отдельной горутине
	go func() {
		slog.Info("Server starting", "address", srv.Addr)
		slog.Info("Swagger docs available at", "url", "http://"+srv.Addr+"/swagger/index.html")
		
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			log.Fatal(err)
		}
	}()

	// 9. Graceful shutdown - ждем сигнал завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	// Блокируем до получения сигнала
	<-quit
	slog.Info("Shutting down server...")

	// Даем 30 секунд на завершение текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		log.Fatal(err)
	}

	slog.Info("Server stopped gracefully")
}

// setupLogger настраивает slog логгер
func setupLogger(level string) {
	var logLevel slog.Level
	
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	// Создаем JSON handler для структурированных логов
	opts := &slog.HandlerOptions{
		Level: logLevel,
	}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)
	
	slog.SetDefault(logger)
}
