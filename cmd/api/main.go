package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gharsallahmoez/multi-tenant-api/internal/auth"
	"github.com/gharsallahmoez/multi-tenant-api/internal/config"
	"github.com/gharsallahmoez/multi-tenant-api/internal/logger"
	"github.com/gharsallahmoez/multi-tenant-api/internal/router"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/gharsallahmoez/multi-tenant-api/internal/store"
)

func main() {
	// Load config and init logger
	cfg := config.New()
	log := logger.CreateLogger(cfg.LogLevel)

	// Setup DB
	db, err := store.NewSQLiteDB(cfg.DatabaseDSN)
	if err != nil {
		log.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			log.Error("failed to close database connection", "error", closeErr)
		}
	}()

	if err := store.Init(db, cfg.SqlDir, log); err != nil {
		log.Error("failed to initialize DB", "error", err)
		os.Exit(1)
	}

	if err := store.Seed(db, cfg.SeedFile, log); err != nil {
		log.Error("failed to seed data", "error", err)
		os.Exit(1)
	}

	userRepo := store.NewUserRepository(db)
	projectRepo := store.NewProjectRepository(db)
	jwtSvc := auth.NewJWTService(cfg.JWTSecret, cfg.JWTExpiryHours)

	authSvc := service.NewAuthService(userRepo, jwtSvc, log)
	projectSvc := service.NewProjectService(projectRepo, log)

	r := router.New(authSvc, projectSvc, jwtSvc, log)

	// setup server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// start the Server
	go func() {
		log.Info("server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
	}
	log.Info("server stopped")
}
