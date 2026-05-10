// Package main is the entry point for the MaiMelali Auth Service.
// It wires together all dependencies (config, DB pool, JWT manager,
// repository, service, middleware, handlers) and starts the HTTP server.
//
// Startup order:
//  1. Load config from environment
//  2. Initialise structured logger
//  3. Connect to PostgreSQL
//  4. Build dependency graph (repo → service → handler)
//  5. Register routes
//  6. Start server with graceful shutdown on SIGINT/SIGTERM
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/maimelali/auth-service/internal/config"
	"github.com/maimelali/auth-service/internal/handler"
	"github.com/maimelali/auth-service/internal/middleware"
	"github.com/maimelali/auth-service/internal/repository"
	"github.com/maimelali/auth-service/internal/service"
	"github.com/maimelali/auth-service/internal/utils"
)

func main() {
	// ── 1. Load configuration ────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.Exit(1)
	}

	// ── 2. Initialise logger ─────────────────────────────────────────────────
	logLevel := slog.LevelInfo
	if cfg.Server.Env == "development" {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	logger.Info("starting MaiMelali Auth Service",
		slog.String("version", cfg.App.Version),
		slog.String("env", cfg.Server.Env),
		slog.String("port", cfg.Server.Port),
	)

	// ── 3. Connect to PostgreSQL ─────────────────────────────────────────────
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := repository.NewPostgresPool(
		ctx,
		cfg.Database.DSN(),
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
	)
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer dbPool.Close()
	logger.Info("database connection established")

	// ── 4. Build dependency graph ────────────────────────────────────────────
	repo := repository.NewPostgresRepository(dbPool)

	jwtManager := utils.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	authService := service.NewAuthService(repo, jwtManager, logger)
	authHandler := handler.NewAuthHandler(authService, logger)

	// ── 5. Configure Gin router ───────────────────────────────────────────────
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New() // Use gin.New() instead of gin.Default() — we add our own middleware
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestLoggerMiddleware(logger))

	// Health check — no auth, no rate limit
	router.GET("/api/v1/health", authHandler.HealthCheck)

	// Auth routes — apply rate limiting to prevent brute-force
	rateLimit := middleware.RateLimitMiddleware(
		cfg.RateLimit.Requests,
		cfg.RateLimit.Window,
	)

	v1 := router.Group("/api/v1/auth")
	{
		// Public routes (rate-limited)
		v1.POST("/register", rateLimit, authHandler.Register)
		v1.POST("/login", rateLimit, authHandler.Login)
		v1.POST("/refresh", rateLimit, authHandler.RefreshToken)
		v1.POST("/logout", authHandler.Logout)

		// Protected routes — require valid JWT
		protected := v1.Group("", middleware.AuthMiddleware(jwtManager))
		{
			protected.GET("/me", authHandler.GetMe)
			protected.PUT("/me", authHandler.UpdateMe)
			protected.POST("/change-password", authHandler.ChangePassword)
		}
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Endpoint tidak ditemukan.",
		})
	})

	// ── 6. Start server with graceful shutdown ────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start listening in a goroutine so we can watch for shutdown signals
	go func() {
		logger.Info("HTTP server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Block until OS sends SIGINT or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info("shutdown signal received", slog.String("signal", sig.String()))

	// Give in-flight requests up to 10 seconds to complete
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("server shutdown complete")
}
