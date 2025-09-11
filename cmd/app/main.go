package main

import (
	"context"
	"effective-mobile/internal/config"
	"effective-mobile/internal/pkg/database"
	"effective-mobile/internal/pkg/logger"
	"effective-mobile/internal/repository/postgres"
	"effective-mobile/internal/service"
	router "effective-mobile/internal/transport/http"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "effective-mobile/internal/docs"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// @title Subscriptions API
// @version 1.0
// @description REST API для управления подписками пользователей
// @host localhost:8080
// @BasePath /api/v1
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	log := logger.New(cfg.Logger.Level, cfg.Environment == "development")

	log.Info().Msg("Starting subscriptions service")
	log.Info().Str("environment", cfg.Environment).Msg("Environment loaded")

	db, err := database.NewPostgresConnection(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	log.Info().Msg("Database connection established")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	if err := runMigrations(dsn); err != nil {
		log.Fatal().Err(err).Msg("Failed to run migrations")
	}

	log.Info().Msg("Database migrations completed")

	subscriptionRepo := postgres.NewSubscriptionRepository(db, log)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo, log)

	handler := router.NewRouter(subscriptionService, log, cfg.Environment == "development")

	srv := &http.Server{
		Addr:         ":" + cfg.HTTP.Port,
		Handler:      handler,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	go func() {
		log.Info().
			Str("port", cfg.HTTP.Port).
			Str("environment", cfg.Environment).
			Msg("Starting HTTP server")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server stopped")
}

func runMigrations(databaseURL string) error {
	// Проверяем существование папки миграций
	migrationPath := "/migrations" // используем абсолютный путь

	if _, err := os.Stat(migrationPath); os.IsNotExist(err) {
		return fmt.Errorf("migrations directory not found at %s", migrationPath)
	}

	// Выводим содержимое папки для отладки
	files, err := os.ReadDir(migrationPath)
	if err == nil {
		fmt.Printf("Migration files in %s:\n", migrationPath)
		for _, file := range files {
			fmt.Println(" -", file.Name())
		}
	}

	// ВАЖНО: используйте file:// с абсолютным путем
	m, err := migrate.New("file:///migrations", databaseURL)
	if err != nil {
		fmt.Printf("Failed to create migration instance: %v\n", err)
		return err
	}
	defer m.Close()

	fmt.Println("Running migrations with DSN:", databaseURL)

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		fmt.Printf("Migration error: %v\n", err)
		return err
	}

	fmt.Println("Migrations completed successfully")
	return nil
}
