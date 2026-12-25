package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/httpserver"
)

func TestHomeIsPublic(t *testing.T) {
	t.Setenv("AUTH_MODE", "iam")
	t.Setenv("PUBLIC_BASE_URL", "https://bridge.example.com")
	t.Setenv("ADDON_AUDIENCE", "https://bridge.example.com")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	srv := httpserver.Server{Config: cfg}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestIAMRejectsMissingToken(t *testing.T) {
	t.Setenv("AUTH_MODE", "iam")
	t.Setenv("PUBLIC_BASE_URL", "https://bridge.example.com")
	t.Setenv("ADDON_AUDIENCE", "https://bridge.example.com")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	srv := httpserver.Server{Config: cfg}
	req := httptest.NewRequest(http.MethodPost, "/addon/home", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}
