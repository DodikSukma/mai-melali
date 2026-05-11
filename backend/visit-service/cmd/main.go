// Package main is the entry point for the MaiMelali Visit Service.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maimelali/visit-service/internal/config"
	"github.com/maimelali/visit-service/internal/handler"
	"github.com/maimelali/visit-service/internal/middleware"
	"github.com/maimelali/visit-service/internal/repository"
	"github.com/maimelali/visit-service/internal/service"
	"github.com/maimelali/visit-service/internal/utils"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	logger.Info("starting "+cfg.App.Name,
		"version", cfg.App.Version,
		"env", cfg.Server.Env,
		"port", cfg.Server.Port,
	)

	// ── Database ────────────────────────────────────────────────────────────────
	ctx, cancel := context.WithTimeout(context.Background(), cfg.DB.ConnTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DB.DSN)
	if err != nil {
		logger.Error("failed to create DB pool", "error", err)
		os.Exit(1)
	}
	if err := pool.Ping(ctx); err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("database connection established")

	// ── Dependencies ────────────────────────────────────────────────────────────
	qrRepo    := repository.NewQRRepository(pool)
	visitRepo := repository.NewVisitRepository(pool)

	bizClient   := handler.NewBusinessClient(cfg.Services.BusinessServiceURL)
	pointClient := handler.NewPointClient(cfg.Services.PointServiceURL)

	jwtManager := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry)

	qrSvc    := service.NewQRService(qrRepo, bizClient, cfg.QR.BaseURL, logger)
	visitSvc := service.NewVisitService(visitRepo, qrRepo, bizClient, pointClient, logger)

	qrH    := handler.NewQRHandler(qrSvc, logger)
	visitH := handler.NewVisitHandler(visitSvc, logger)

	// ── Router ──────────────────────────────────────────────────────────────────
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.RequestLoggerMiddleware(logger))

	r.GET("/api/v1/health", visitH.HealthCheck)

	auth            := middleware.AuthMiddleware(jwtManager)
	requireGuide    := middleware.RequireRole("guide")
	requireBusiness := middleware.RequireRole("business_owner")

	v1 := r.Group("/api/v1", auth)
	{
		// QR endpoints
		qr := v1.Group("/qr")
		{
			qr.GET("/scan/:code",              requireGuide,    qrH.ValidateQR)
			qr.GET("/:business_id",            requireBusiness, qrH.GetQRsByBusiness)
			qr.POST("/generate/:business_id",  requireBusiness, qrH.GenerateQR)
			qr.PUT("/:qr_id/deactivate",       requireBusiness, qrH.DeactivateQR)
		}

		// Visit endpoints
		visits := v1.Group("/visits")
		{
			visits.POST("/scan",                      requireGuide,    visitH.ScanQR)
			visits.GET("",                            requireGuide,    visitH.GetGuideVisits)
			visits.GET("/stats",                      requireGuide,    visitH.GetGuideStats)
			visits.GET("/business/:business_id",      requireBusiness, visitH.GetBusinessVisits)
			visits.PUT("/:id/confirm",                requireBusiness, visitH.ConfirmVisit)
			visits.PUT("/:id/reject",                 requireBusiness, visitH.RejectVisit)
			visits.GET("/stats/:business_id",         requireBusiness, visitH.GetBusinessStats)
		}
	}

	// ── HTTP Server ─────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("HTTP server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server stopped")
}
