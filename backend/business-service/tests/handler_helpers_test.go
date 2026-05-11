// Package tests — shared HTTP test helpers for handler integration tests.
package tests

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/maimelali/business-service/internal/handler"
	"github.com/maimelali/business-service/internal/middleware"
	"github.com/maimelali/business-service/internal/models"
	"github.com/maimelali/business-service/internal/service"
	"github.com/maimelali/business-service/internal/utils"
)

const testJWTSecret = "test-secret-key-for-handler-tests-32ch"

// makeToken generates a signed HS256 test JWT.
func makeToken(userID uuid.UUID, roles []string) string {
	claims := utils.JWTClaims{
		UserID: userID.String(),
		Email:  "test@example.com",
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}

// makeExpiredToken returns a JWT that is already expired.
func makeExpiredToken(userID uuid.UUID) string {
	claims := utils.JWTClaims{
		UserID: userID.String(),
		Email:  "test@example.com",
		Roles:  []string{"guide"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}

// setupRouter builds a test Gin engine with the full middleware and route stack.
func setupRouter(
	bizRepo *MockBusinessRepository,
	rewardRepo *MockRewardRepository,
	offerRepo *MockOfferRepository,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger := slog.Default()
	jwtManager := utils.NewJWTManager(testJWTSecret, time.Hour)

	bizSvc := service.NewBusinessService(bizRepo, logger)
	rewardSvc := service.NewRewardService(rewardRepo, bizRepo, logger)
	offerSvc := service.NewOfferService(offerRepo, bizRepo, logger)

	bh := handler.NewBusinessHandler(bizSvc, logger)
	rh := handler.NewRewardHandler(rewardSvc, logger)
	oh := handler.NewOfferHandler(offerSvc, logger)

	auth := middleware.AuthMiddleware(jwtManager)
	requireBusiness := middleware.RequireRole("business_owner")
	requireGuide := middleware.RequireRole("guide")

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/api/v1/health", bh.HealthCheck)

	v1 := r.Group("/api/v1", auth)
	{
		biz := v1.Group("/businesses")
		{
			biz.GET("", bh.GetBusinesses)
			biz.GET("/:id", bh.GetBusinessByID)
			biz.GET("/:id/rewards", rh.GetRewards)
			biz.GET("/:id/offers", oh.GetOffersByBusiness)

			bizOwner := biz.Group("", requireBusiness)
			{
				bizOwner.POST("", bh.CreateBusiness)
				bizOwner.GET("/my", bh.GetMyBusinesses)
				bizOwner.PUT("/:id", bh.UpdateBusiness)
				bizOwner.DELETE("/:id", bh.DeleteBusiness)
				bizOwner.POST("/:id/invite", bh.InviteGuide)
				bizOwner.GET("/:id/guides", bh.GetGuides)
				bizOwner.PUT("/:id/guides/:guide_id", bh.UpdateGuideStatus)
				bizOwner.POST("/:id/rewards", rh.CreateReward)
				bizOwner.PUT("/:id/rewards/:reward_id", rh.UpdateReward)
				bizOwner.DELETE("/:id/rewards/:reward_id", rh.DeleteReward)
				bizOwner.POST("/:id/offers", oh.CreateOffer)
				bizOwner.PUT("/:id/offers/:offer_id", oh.UpdateOffer)
				bizOwner.DELETE("/:id/offers/:offer_id", oh.DeleteOffer)
			}
		}

		guides := v1.Group("/guides", requireGuide)
		{
			guides.GET("/my-businesses", bh.GetMyBusinessesGuide)
			guides.POST("/join/:business_id", bh.JoinBusiness)
		}

		offers := v1.Group("/offers", requireGuide)
		{
			offers.GET("", oh.GetActiveOffers)
			offers.GET("/:id", oh.GetOfferByID)
		}
	}
	return r
}

// doRequest fires an HTTP request and returns the recorder.
func doRequest(r *gin.Engine, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// decodeSuccess unmarshals the response body as APIResponse.
func decodeSuccess(w *httptest.ResponseRecorder) models.APIResponse {
	var resp models.APIResponse
	_ = json.NewDecoder(w.Body).Decode(&resp)
	return resp
}

// decodeError unmarshals the response body as APIError.
func decodeError(w *httptest.ResponseRecorder) models.APIError {
	var resp models.APIError
	_ = json.NewDecoder(w.Body).Decode(&resp)
	return resp
}
