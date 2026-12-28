package openapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	h, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}
	if h == nil {
		t.Fatal("New() returned nil handler")
	}
	if len(h.spec) == 0 {
		t.Fatal("spec is empty")
	}
}

func TestSpec(t *testing.T) {
	h, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	rec := httptest.NewRecorder()

	h.Spec(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d; want %d", rec.Code, http.StatusOK)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("Content-Type = %q; want %q", ct, "application/json")
	}

	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}

	if _, ok := doc["openapi"]; !ok {
		t.Error("response JSON missing 'openapi' key")
	}
	if _, ok := doc["info"]; !ok {
		t.Error("response JSON missing 'info' key")
	}
	if _, ok := doc["paths"]; !ok {
		t.Error("response JSON missing 'paths' key")
	}
}
