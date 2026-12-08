package feature

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if got := r.URL.Path; got != "/features/v1" {
			t.Errorf("unexpected path: %s", got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[{"id":"a3f7c219-4b82-4e1d-9c56-81d2e7f34a90","name":"RHEL-OS-x86_64","rules":[{"matchProducts":[{"engIds":[68,69],"skuCodes":null}],"excludeProducts":[]}],"createdBy":"rshukla","createdDate":"2026-08-27T19:22:39.000+0000","lastModifiedBy":"Update_SVCRH03891","lastModifiedDate":"2026-11-23T06:28:31.987+0000"}]}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	features, err := client.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(features) != 1 {
		t.Fatalf("expected 1 feature, got %d", len(features))
	}
	if features[0].ID != "a3f7c219-4b82-4e1d-9c56-81d2e7f34a90" {
		t.Errorf("unexpected id: %s", features[0].ID)
	}
	if features[0].Name != "RHEL-OS-x86_64" {
		t.Errorf("expected name RHEL-OS-x86_64, got %s", features[0].Name)
	}
	if len(features[0].Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(features[0].Rules))
	}
	if len(features[0].Rules[0].MatchProducts) != 1 {
		t.Fatalf("expected 1 matchProduct, got %d", len(features[0].Rules[0].MatchProducts))
	}
	if len(features[0].Rules[0].MatchProducts[0].EngIds) != 2 {
		t.Errorf("expected 2 engIds, got %d", len(features[0].Rules[0].MatchProducts[0].EngIds))
	}
	if features[0].CreatedBy == nil || *features[0].CreatedBy != "rshukla" {
		t.Errorf("unexpected createdBy: %v", features[0].CreatedBy)
	}
}

func TestList_NullableFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[{"id":"3807cd9a-91df-4776-96f3-c20b73dc97f8","name":"CCSP","rules":[],"createdBy":null,"createdDate":null,"lastModifiedBy":"dcrissma","lastModifiedDate":"2026-12-07T14:21:45.576+0000"}]}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	features, err := client.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(features) != 1 {
		t.Fatalf("expected 1 feature, got %d", len(features))
	}
	if features[0].CreatedBy != nil {
		t.Errorf("expected nil createdBy, got %v", *features[0].CreatedBy)
	}
	if features[0].CreatedDate != nil {
		t.Errorf("expected nil createdDate, got %v", *features[0].CreatedDate)
	}
	if features[0].LastModifiedBy == nil || *features[0].LastModifiedBy != "dcrissma" {
		t.Errorf("unexpected lastModifiedBy: %v", features[0].LastModifiedBy)
	}
}

func TestList_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	_, err := client.List(context.Background())
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestList_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	_, err := client.List(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestList_EmptyFeatures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[]}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	features, err := client.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(features) != 0 {
		t.Fatalf("expected 0 features, got %d", len(features))
	}
}
