package httpserver

import (
	"net/http"
	"strings"

	"google.golang.org/api/idtoken"
)

func (s Server) authorizeAddon(w http.ResponseWriter, r *http.Request) bool {
	if s.Config.AuthMode == "off" {
		return true
	}
	raw := bearerToken(r.Header.Get("Authorization"))
	if raw == "" {
		http.Error(w, "missing Google ID token", http.StatusUnauthorized)
		return false
	}
	audience := strings.TrimRight(strings.TrimSpace(s.Config.AddonAudience), "/")
	if audience == "" {
		audience = strings.TrimRight(strings.TrimSpace(s.Config.PublicBaseURL), "/")
	}
	if audience == "" {
		http.Error(w, "add-on audience is not configured", http.StatusServiceUnavailable)
		return false
	}
	payload, err := idtoken.Validate(r.Context(), raw, audience)
	if err != nil {
		if s.Log != nil {
			s.Log.Warn("addon token", "error", err.Error())
		}
		http.Error(w, "Google ID token was rejected", http.StatusUnauthorized)
		return false
	}
	email, _ := payload.Claims["email"].(string)
	expected := strings.TrimSpace(s.Config.ExpectedServiceAccount)
	if expected != "" && !strings.EqualFold(email, expected) {
		if s.Log != nil {
			s.Log.Warn("addon token email mismatch")
		}
		http.Error(w, "Google ID token was rejected", http.StatusUnauthorized)
		return false
	}
	return true
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(header[len(prefix):])
}
