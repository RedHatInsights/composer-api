package feature

import (
	featureservice "github.com/RedHatInsights/composer-api/internal/service/feature"
)

type Handler struct {
	FeatureService *featureservice.Client
}

func New(fs *featureservice.Client) *Handler {
	return &Handler{FeatureService: fs}
}
