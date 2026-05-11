// Package main is the entry point for the MaiMelali Business Service.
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

	"github.com/maimelali/business-service/internal/config"
	"github.com/maimelali/business-service/internal/handler"
	"github.com/maimelali/business-service/internal/middleware"
	"github.com/maimelali/business-service/internal/repository"
	"github.com/maimelali/business-service/internal/service"
	"github.com/maimelali/business-service/internal/utils"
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

	logger.Info("starting MaiMelali Business Service",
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
	businessRepo := repository.NewBusinessRepository(pool)
	rewardRepo := repository.NewRewardRepository(pool)
	offerRepo := repository.NewOfferRepository(pool)

	jwtManager := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry)

	businessSvc := service.NewBusinessService(businessRepo, logger)
	rewardSvc := service.NewRewardService(rewardRepo, businessRepo, logger)
	offerSvc := service.NewOfferService(offerRepo, businessRepo, logger)

	businessHandler := handler.NewBusinessHandler(businessSvc, logger)
	rewardHandler := handler.NewRewardHandler(rewardSvc, logger)
	offerHandler := handler.NewOfferHandler(offerSvc, logger)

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
	requireBusiness := middleware.RequireRole("business_owner")
	requireGuide := middleware.RequireRole("guide")

	// Health — no auth
	router.GET("/api/v1/health", businessHandler.HealthCheck)

	v1 := router.Group("/api/v1", rateLimit, auth)
	{
		// ── Business endpoints ────────────────────────────────────────────
		biz := v1.Group("/businesses")
		{
			// All authenticated users
			biz.GET("", businessHandler.GetBusinesses)
			biz.GET("/:id", businessHandler.GetBusinessByID)
			biz.GET("/:id/rewards", rewardHandler.GetRewards)
			biz.GET("/:id/offers", offerHandler.GetOffersByBusiness)

			// Business-owner only
			bizOwner := biz.Group("", requireBusiness)
			{
				bizOwner.POST("", businessHandler.CreateBusiness)
				bizOwner.GET("/my", businessHandler.GetMyBusinesses)
				bizOwner.PUT("/:id", businessHandler.UpdateBusiness)
				bizOwner.DELETE("/:id", businessHandler.DeleteBusiness)
				bizOwner.POST("/:id/invite", businessHandler.InviteGuide)
				bizOwner.GET("/:id/guides", businessHandler.GetGuides)
				bizOwner.PUT("/:id/guides/:guide_id", businessHandler.UpdateGuideStatus)
				bizOwner.POST("/:id/rewards", rewardHandler.CreateReward)
				bizOwner.PUT("/:id/rewards/:reward_id", rewardHandler.UpdateReward)
				bizOwner.DELETE("/:id/rewards/:reward_id", rewardHandler.DeleteReward)
				bizOwner.POST("/:id/offers", offerHandler.CreateOffer)
				bizOwner.PUT("/:id/offers/:offer_id", offerHandler.UpdateOffer)
				bizOwner.DELETE("/:id/offers/:offer_id", offerHandler.DeleteOffer)
			}
		}

		// ── Guide endpoints ───────────────────────────────────────────────
		guides := v1.Group("/guides", requireGuide)
		{
			guides.GET("/my-businesses", businessHandler.GetMyBusinessesGuide)
			guides.POST("/join/:business_id", businessHandler.JoinBusiness)
		}

		// ── Offer browse — guide only ─────────────────────────────────────
		offers := v1.Group("/offers", requireGuide)
		{
			offers.GET("", offerHandler.GetActiveOffers)
			offers.GET("/:id", offerHandler.GetOfferByID)
		}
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
