package feature

import (
	"log/slog"
	"net/http"

	"github.com/RedHatInsights/composer-api/internal/response"
)

const hardcodedAccountID = "15212323"

type FeatureSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ListAPIResponse struct {
	Features []FeatureSummary `json:"features"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	accountFeatures, err := h.FeatureService.ListByAccount(ctx, hardcodedAccountID)
	if err != nil {
		slog.ErrorContext(ctx, "failed to list features by account", "error", err)
		response.WriteError(ctx, w, response.InternalServerError().WithReasonStr("failed to retrieve features"))
		return
	}

	allFeatures, err := h.FeatureService.List(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "failed to list all features", "error", err)
		response.WriteError(ctx, w, response.InternalServerError().WithReasonStr("failed to retrieve features"))
		return
	}

	nameToID := make(map[string]string, len(allFeatures))
	for _, f := range allFeatures {
		nameToID[f.Name] = f.ID
	}

	var result []FeatureSummary
	for _, af := range accountFeatures {
		id, ok := nameToID[af.Name]
		if !ok {
			slog.ErrorContext(ctx, "feature_id not found from feature_service", "feature", af.Name)
			response.WriteError(ctx, w, response.InternalServerError().WithReasonStr("failed to resolve feature: "+af.Name))
			return
		}
		result = append(result, FeatureSummary{ID: id, Name: af.Name})
	}

	if result == nil {
		result = []FeatureSummary{}
	}

	response.WriteJSON(ctx, w, http.StatusOK, ListAPIResponse{Features: result})
}
