package feature

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListByAccount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if got := r.URL.Path; got != "/features/v2/featureStatus" {
			t.Errorf("unexpected path: %s", got)
		}
		if got := r.URL.Query().Get("accountId"); got != "12345" {
			t.Errorf("expected accountId=12345, got %s", got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[{"name":"RHEL-OS-x86_64","startDate":"2026-02-10T10:00:00.000+0000","endDate":"2027-02-10T09:59:59.000+0000"}]}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	features, err := client.ListByAccount(context.Background(), "12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(features) != 1 {
		t.Fatalf("expected 1 feature, got %d", len(features))
	}
	if features[0].Name != "RHEL-OS-x86_64" {
		t.Errorf("expected name RHEL-OS-x86_64, got %s", features[0].Name)
	}
	if features[0].StartDate != "2026-02-10T10:00:00.000+0000" {
		t.Errorf("unexpected startDate: %s", features[0].StartDate)
	}
	if features[0].EndDate != "2027-02-10T09:59:59.000+0000" {
		t.Errorf("unexpected endDate: %s", features[0].EndDate)
	}
}

func TestListByAccount_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	_, err := client.ListByAccount(context.Background(), "12345")
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestListByAccount_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	_, err := client.ListByAccount(context.Background(), "12345")
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestListByAccount_EmptyFeatures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[]}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	features, err := client.ListByAccount(context.Background(), "12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(features) != 0 {
		t.Fatalf("expected 0 features, got %d", len(features))
	}
}

func TestListByAccount_AccountIDEscaped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("accountId"); got != "id with spaces" {
			t.Errorf("expected escaped accountId, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"features":[]}`))
	}))
	defer srv.Close()

	client := &Client{HTTP: srv.Client(), BaseURL: srv.URL}
	_, err := client.ListByAccount(context.Background(), "id with spaces")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
