package feature

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type Feature struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Rules            []Rule  `json:"rules"`
	CreatedBy        *string `json:"createdBy"`
	CreatedDate      *string `json:"createdDate"`
	LastModifiedBy   *string `json:"lastModifiedBy"`
	LastModifiedDate *string `json:"lastModifiedDate"`
}

type Rule struct {
	MatchProducts   []ProductMatch `json:"matchProducts"`
	ExcludeProducts []ProductMatch `json:"excludeProducts"`
}

type ProductMatch struct {
	SkuCodes            []string `json:"skuCodes"`
	EngIds              []int    `json:"engIds"`
	IsManagement        *bool    `json:"isManagement"`
	IsMetered           *bool    `json:"isMetered"`
	PrimaryBusinessUnit *string  `json:"primaryBusinessUnit"`
	Roles               []string `json:"roles"`
	LevelOnes           []string `json:"levelOnes"`
	LevelTwos           []string `json:"levelTwos"`
	SpecialPricingFlags []string `json:"specialPricingFlags"`
	OfferingPrograms    []string `json:"offeringPrograms"`
}

type listFeaturesResponse struct {
	Features []Feature `json:"features"`
}

func (c *Client) List(ctx context.Context) ([]Feature, error) {
	reqURL := fmt.Sprintf("%s/features/v1", c.BaseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating feature service request: %w", err)
	}

	slog.InfoContext(ctx, "calling feature service", "method", req.Method, "url", reqURL)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling feature service: %w", err)
	}
	defer resp.Body.Close()

	slog.InfoContext(ctx, "feature service responded", "method", req.Method, "url", reqURL, "status", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feature service returned status %d", resp.StatusCode)
	}

	var result listFeaturesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding feature service response: %w", err)
	}

	return result.Features, nil
}
