// Package handler provides HTTP handlers and inter-service HTTP clients.
package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/maimelali/visit-service/internal/models"
	"github.com/maimelali/visit-service/internal/service"
)

const httpTimeout = 5 * time.Second

// httpBusinessClient implements service.BusinessClient using the Business Service REST API.
type httpBusinessClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewBusinessClient constructs an httpBusinessClient targeting the given base URL.
func NewBusinessClient(baseURL string) service.BusinessClient {
	return &httpBusinessClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: httpTimeout},
	}
}

// GetBusiness fetches a BusinessSummary from the Business Service.
func (c *httpBusinessClient) GetBusiness(ctx context.Context, businessID uuid.UUID) (*models.BusinessSummary, error) {
	url := fmt.Sprintf("%s/api/v1/businesses/%s", c.baseURL, businessID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("BusinessClient.GetBusiness: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, service.ErrBusinessNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("BusinessClient.GetBusiness: unexpected status %d", resp.StatusCode)
	}

	var envelope struct {
		Data struct {
			ID       uuid.UUID `json:"id"`
			Name     string    `json:"name"`
			Category string    `json:"category"`
			City     string    `json:"city"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("BusinessClient.GetBusiness: decode: %w", err)
	}

	return &models.BusinessSummary{
		ID:       envelope.Data.ID,
		Name:     envelope.Data.Name,
		Category: envelope.Data.Category,
		City:     envelope.Data.City,
	}, nil
}

// IsBusinessOwner checks ownership by comparing owner_id from the business record.
func (c *httpBusinessClient) IsBusinessOwner(ctx context.Context, businessID, callerID uuid.UUID) (bool, error) {
	biz, err := c.GetBusiness(ctx, businessID)
	if err != nil {
		return false, err
	}
	// The full business record includes owner_id; use a local struct to capture it.
	url := fmt.Sprintf("%s/api/v1/businesses/%s", c.baseURL, businessID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("BusinessClient.IsBusinessOwner: %w", err)
	}
	defer resp.Body.Close()

	var envelope struct {
		Data struct {
			OwnerID uuid.UUID `json:"owner_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return false, fmt.Errorf("BusinessClient.IsBusinessOwner: decode: %w", err)
	}
	_ = biz // already fetched above; owner check from second decode
	return envelope.Data.OwnerID == callerID, nil
}

// httpPointClient implements service.PointClient using the Point Service REST API.
type httpPointClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewPointClient constructs an httpPointClient targeting the given base URL.
func NewPointClient(baseURL string) service.PointClient {
	return &httpPointClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: httpTimeout},
	}
}

// EarnPoints POSTs to /api/v1/points/earn and returns the guide's new balance.
// If the Point Service is unreachable, returns 0 and an error (non-fatal to the caller).
func (c *httpPointClient) EarnPoints(ctx context.Context, req service.EarnPointsRequest) (int, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("PointClient.EarnPoints: marshal: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/points/earn", c.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return 0, fmt.Errorf("PointClient.EarnPoints: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return 0, fmt.Errorf("PointClient.EarnPoints: unexpected status %d", resp.StatusCode)
	}

	var envelope struct {
		Data struct {
			NewBalance int `json:"new_balance"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return 0, fmt.Errorf("PointClient.EarnPoints: decode: %w", err)
	}
	return envelope.Data.NewBalance, nil
}
