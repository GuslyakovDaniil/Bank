package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"bank-api/internal/config"
	"bank-api/internal/handler"
	"bank-api/internal/pkg/logger"
	"bank-api/internal/repository"
	"bank-api/internal/service"
)

func main() {
	logger.Init()
	cfg := config.LoadConfig()

	db, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		logger.Log.Fatalf("DB error: %v", err)
	}
	defer db.Close()

	// Инициализация слоев
	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	cardRepo := repository.NewCardRepository(db)
	creditRepo := repository.NewCreditRepository(db)

	authService := service.NewAuthService(userRepo)
	accountService := service.NewAccountService(accountRepo)
	cardService := service.NewCardService(cardRepo, accountRepo)
	creditService := service.NewCreditService(creditRepo, accountRepo)

	authHandler := handler.NewAuthHandler(authService)
	accountHandler := handler.NewAccountHandler(accountService)
	cardHandler := handler.NewCardHandler(cardService)
	creditHandler := handler.NewCreditHandler(creditService)

	// Запуск шедулера
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go service.StartScheduler(ctx, creditRepo)

	router := handler.NewRouter(authHandler, accountHandler, cardHandler, creditHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		logger.Log.Infof("Server started on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("Listen error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Log.Fatal("Server forced to shutdown")
	}
	logger.Log.Info("Server exited properly")
}
