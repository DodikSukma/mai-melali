// Package main is the entry point for the MaiMelali Point Service.
// Startup order:
//  1. Load config from environment
//  2. Initialise structured logger
//  3. Connect to PostgreSQL
//  4. Build dependency graph (repo → service → handler)
//  5. Register all routes
//  6. Start HTTP server with graceful shutdown on SIGINT/SIGTERM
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

	"github.com/maimelali/point-service/internal/config"
	"github.com/maimelali/point-service/internal/handler"
	"github.com/maimelali/point-service/internal/middleware"
	"github.com/maimelali/point-service/internal/repository"
	"github.com/maimelali/point-service/internal/service"
	"github.com/maimelali/point-service/internal/utils"
)

func main() {
	// ── 1. Load configuration ─────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.Exit(1)
	}

	// ── 2. Initialise structured logger ───────────────────────────────────────
	logLevel := slog.LevelInfo
	if cfg.Server.Env == "development" {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	logger.Info("starting MaiMelali Point Service",
		slog.String("version", cfg.App.Version),
		slog.String("env", cfg.Server.Env),
		slog.String("port", cfg.Server.Port),
	)

	// ── 3. Connect to PostgreSQL ──────────────────────────────────────────────
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := repository.NewPostgresPool(ctx, cfg.Database.DSN(), cfg.Database.MaxOpenConns, cfg.Database.MaxIdleConns)
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("database connection established")

	// ── 4. Build dependency graph ─────────────────────────────────────────────
	repo := repository.NewPostgresRepository(pool)

	jwtManager := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry)

	pointService := service.NewPointService(repo, logger)
	pointHandler := handler.NewPointHandler(pointService, logger)

	// ── 5. Configure Gin router ───────────────────────────────────────────────
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestLoggerMiddleware(logger))

	rateLimit := middleware.RateLimitMiddleware(cfg.RateLimit.Requests, cfg.RateLimit.Window)
	auth := middleware.AuthMiddleware(jwtManager)
	requireGuide := middleware.RequireRole("guide")
	requireBusiness := middleware.RequireRole("business_owner")

	// Health — no auth
	router.GET("/api/v1/health", pointHandler.HealthCheck)

	v1 := router.Group("/api/v1/points", rateLimit, auth)
	{
		// Guide-only endpoints
		guide := v1.Group("", requireGuide)
		{
			guide.GET("/balance", pointHandler.GetBalance)
			guide.GET("/balance/:business_id", pointHandler.GetBalanceByBusiness)
			guide.GET("/transactions", pointHandler.GetTransactions)
			guide.GET("/transactions/:business_id", pointHandler.GetTransactionsByBusiness)
			guide.POST("/redeem", pointHandler.RedeemPoints)
			guide.GET("/redemptions", pointHandler.GetRedemptions)
		}

		// Business-owner-only endpoints
		business := v1.Group("", requireBusiness)
		{
			business.POST("/earn", pointHandler.EarnPoints)
			business.POST("/rules", pointHandler.CreateRule)
			business.PUT("/rules/:id", pointHandler.UpdateRule)
			business.GET("/redemptions/incoming", pointHandler.GetIncomingRedemptions)
			business.PUT("/redemptions/:id/approve", pointHandler.ApproveRedemption)
			business.PUT("/redemptions/:id/reject", pointHandler.RejectRedemption)
		}

		// Accessible to all authenticated roles
		v1.GET("/rules/:business_id", pointHandler.GetRules)
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Endpoint tidak ditemukan."})
	})

	// ── 6. Start server with graceful shutdown ────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("HTTP server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	logger.Info("shutdown signal received", slog.String("signal", sig.String()))

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("server shutdown complete")
}
