package feature

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RedHatInsights/composer-api/internal/response"
	featureservice "github.com/RedHatInsights/composer-api/internal/service/feature"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *featureservice.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &featureservice.Client{HTTP: srv.Client(), BaseURL: srv.URL}
}

func TestList(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/features/v2/featureStatus":
			w.Write([]byte(`{"features":[{"name":"RHEL-OS-x86_64","startDate":"2026-02-10T10:00:00.000+0000","endDate":"2027-02-10T09:59:59.000+0000"},{"name":"ansible","startDate":"2026-02-10T10:00:00.000+0000","endDate":"2027-02-10T09:59:59.000+0000"}]}`))
		case "/features/v1":
			w.Write([]byte(`{"features":[{"id":"abc-123","name":"RHEL-OS-x86_64","rules":[]},{"id":"def-456","name":"ansible","rules":[]},{"id":"ghi-789","name":"RHEL-HA-x86_64","rules":[]}]}`))
		}
	})

	h := New(client)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/features", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp response.Response
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	body, ok := resp.Body.(map[string]any)
	if !ok {
		t.Fatalf("expected body to be a map, got %T", resp.Body)
	}

	features, ok := body["features"].([]any)
	if !ok {
		t.Fatalf("expected features to be a list, got %T", body["features"])
	}
	if len(features) != 2 {
		t.Fatalf("expected 2 features, got %d", len(features))
	}

	first := features[0].(map[string]any)
	if first["id"] != "abc-123" {
		t.Errorf("expected id abc-123, got %v", first["id"])
	}
	if first["name"] != "RHEL-OS-x86_64" {
		t.Errorf("expected name RHEL-OS-x86_64, got %v", first["name"])
	}

	second := features[1].(map[string]any)
	if second["id"] != "def-456" {
		t.Errorf("expected id def-456, got %v", second["id"])
	}
	if second["name"] != "ansible" {
		t.Errorf("expected name ansible, got %v", second["name"])
	}
}

func TestList_UnknownFeatureError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/features/v2/featureStatus":
			w.Write([]byte(`{"features":[{"name":"unknown-feature","startDate":"2026-01-01T00:00:00.000+0000","endDate":"2027-01-01T00:00:00.000+0000"}]}`))
		case "/features/v1":
			w.Write([]byte(`{"features":[{"id":"abc-123","name":"RHEL-OS-x86_64","rules":[]}]}`))
		}
	})

	h := New(client)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/features", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestList_ListByAccountError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/features/v2/featureStatus" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[]}`))
	})

	h := New(client)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/features", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestList_ListAllError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/features/v1" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[{"name":"RHEL-OS-x86_64","startDate":"2026-01-01T00:00:00.000+0000","endDate":"2027-01-01T00:00:00.000+0000"}]}`))
	})

	h := New(client)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/features", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
