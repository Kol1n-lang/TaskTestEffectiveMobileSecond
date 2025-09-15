package main

import (
	v1 "TaskTestEffectiveMobileSecond/internal/api/v1"
	"TaskTestEffectiveMobileSecond/internal/app_logger"
	"TaskTestEffectiveMobileSecond/internal/core/configs"
	_ "TaskTestEffectiveMobileSecond/internal/docs"
	"TaskTestEffectiveMobileSecond/internal/repositories/subscription_repo"
	"TaskTestEffectiveMobileSecond/internal/services/subscription_service"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

func main() {
	cfg := configs.Init()
	err := configs.RunMigrations(cfg.DB.DBUrl())
	if err != nil {
		log.Fatal(err)
	}

	logger := app_logger.NewLogger(cfg.Logger.Level)
	serveMux := http.NewServeMux()
	db, err := configs.CreateDBConnection(cfg.DB.DBUrl())
	if err != nil {
		logger.Error("Failed to create db conn", zap.Error(err))
	}

	defer func() {
		err := db.Close()
		if err != nil {
			logger.Error("Failed to close db connection", zap.Error(err))
		}
	}()

	subscriptionRepo := subscription_repo.NewSubscriptionRepo(db, logger)
	subscriptionService := subscription_service.NewSubscriptionService(subscriptionRepo, logger)

	subscriptionHandler := v1.NewSubscriptionRouter(serveMux, subscriptionService, logger)
	subscriptionHandler.InitHandlers()
	serveMux.Handle("/swagger/", httpSwagger.WrapHandler)
	addr := ":" + cfg.Server.Port
	server := &http.Server{
		Addr:    addr,
		Handler: serveMux,
	}
	logger.Info("Listening on " + addr)

	go func() {
		logger.Info("Listening on " + addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	logger.Info("Shutting down server gracefully...")
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	} else {
		logger.Info("Server exited gracefully")
	}
}
