package openapi

import (
	"net/http"

	"github.com/ghodss/yaml"

	apiv1 "github.com/RedHatInsights/composer-api/api/v1"
)

type Handler struct {
	spec []byte
}

func New() (*Handler, error) {
	raw, err := apiv1.SpecFS.ReadFile("openapi.yml")
	if err != nil {
		return nil, err
	}

	jsonBytes, err := yaml.YAMLToJSON(raw)
	if err != nil {
		return nil, err
	}

	return &Handler{spec: jsonBytes}, nil
}

func (h *Handler) Spec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(h.spec)
}
