package feature

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
)

type AccountFeature struct {
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type listByAccountResponse struct {
	Features []AccountFeature `json:"features"`
}

func (c *Client) ListByAccount(ctx context.Context, accountID string) ([]AccountFeature, error) {
	reqURL := fmt.Sprintf("%s/features/v2/featureStatus?accountId=%s", c.BaseURL, url.QueryEscape(accountID))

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

	var result listByAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding feature service response: %w", err)
	}

	return result.Features, nil
}
