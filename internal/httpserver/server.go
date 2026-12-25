// Package httpserver exposes the Workspace add-on and Drive Open-with endpoints.
package httpserver

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hwpx-workspace/internal/addon"
	"hwpx-workspace/internal/bridge"
	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/convert"
	"hwpx-workspace/internal/drive"
	"hwpx-workspace/internal/rhwp"
)

const sessionCookie = "hwpxbridge_session"

// Server is the Marketplace HTTP process.
type Server struct {
	Config config.Config
	Bridge bridge.Bridge
	Rhwp   rhwp.Runner
	Log    *slog.Logger
}

// Handler returns the HTTP routes.
func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.home)
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /logo", s.logo)
	mux.HandleFunc("GET /manifest", s.manifest)
	mux.HandleFunc("POST /addon/home", s.addonHome)
	mux.HandleFunc("POST /addon/drive", s.addonDrive)
	mux.HandleFunc("POST /addon/docs", s.addonDocs)
	mux.HandleFunc("POST /addon/convert", s.addonConvert)
	mux.HandleFunc("GET /drive/open", s.driveOpen)
	mux.HandleFunc("GET /oauth/callback", s.oauthCallback)
	return mux
}

func (s Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, `<!DOCTYPE html>
<html lang="ko">
<head><meta charset="utf-8"><title>HWPX Bridge</title></head>
<body>
<h1>HWPX Bridge</h1>
<p>Google Docs와 Drive의 부가기능입니다. 이 주소는 브라우저에서 문서를 편집하는 화면이 아닙니다.</p>
<p>Google 문서 또는 Drive 사이드 패널에서 HWPX Bridge를 여세요.</p>
</body>
</html>`)
}

func (s Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s Server) ready(w http.ResponseWriter, r *http.Request) {
	version, err := s.Rhwp.Version(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "rhwp_unavailable", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "rhwp": version})
}

func (s Server) logo(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(placeholderPNG)
}

func (s Server) manifest(w http.ResponseWriter, _ *http.Request) {
	body, err := addon.Manifest(s.Config)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func (s Server) addonHome(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeAddon(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, addon.HomeCard(s.Config))
}

func (s Server) addonDrive(w http.ResponseWriter, r *http.Request) {
	s.renderFileCard(w, r)
}

func (s Server) addonDocs(w http.ResponseWriter, r *http.Request) {
	s.renderFileCard(w, r)
}

func (s Server) renderFileCard(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeAddon(w, r) {
		return
	}
	event, err := decodeEvent(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, addon.ErrorCard("요청을 읽지 못했습니다."))
		return
	}
	file, ok := event.File()
	if !ok {
		writeJSON(w, http.StatusOK, addon.HomeCard(s.Config))
		return
	}
	if file.MimeType == "" && event.Token() != "" {
		meta, err := s.Bridge.Drive.Get(r.Context(), event.Token(), file.ID)
		if err == nil {
			file.MimeType = meta.MimeType
			if file.Title == "" {
				file.Title = meta.Name
			}
		}
	}
	writeJSON(w, http.StatusOK, addon.ActionCard(s.Config, file))
}

func (s Server) addonConvert(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeAddon(w, r) {
		return
	}
	event, err := decodeEvent(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, addon.ErrorCard("요청을 읽지 못했습니다."))
		return
	}
	file, ok := event.File()
	if !ok {
		writeJSON(w, http.StatusOK, addon.ErrorCard("변환할 파일이 없습니다."))
		return
	}
	if !file.Granted {
		writeJSON(w, http.StatusOK, addon.ActionCard(s.Config, file))
		return
	}
	if event.Token() == "" {
		writeJSON(w, http.StatusOK, addon.ErrorCard("Google 사용자 토큰이 없습니다."))
		return
	}
	meta, err := s.Bridge.Drive.Get(r.Context(), event.Token(), file.ID)
	if err != nil {
		s.Log.Error("drive metadata", "error", err.Error(), "file", file.ID)
		writeJSON(w, http.StatusOK, addon.ErrorCard("Drive 파일 정보를 읽지 못했습니다."))
		return
	}
	result, err := s.Bridge.Convert(r.Context(), event.Token(), meta)
	if err != nil {
		s.Log.Error("convert", "error", err.Error(), "file", file.ID, "mime", meta.MimeType)
		writeJSON(w, http.StatusOK, addon.ErrorCard(err.Error()))
		return
	}
	link := result.File.WebViewLink
	if link == "" && result.File.ID != "" {
		link = "https://drive.google.com/file/d/" + url.PathEscape(result.File.ID) + "/view"
	}
	writeJSON(w, http.StatusOK, addon.ResultCard(result.Summary, link))
}

func (s Server) driveOpen(w http.ResponseWriter, r *http.Request) {
	if s.Config.OAuthClientID == "" || s.Config.OAuthClientSecret == "" || s.Config.OAuthRedirectURL == "" {
		http.Error(w, "Drive Open-with requires OAUTH_CLIENT_ID, OAUTH_CLIENT_SECRET, and OAUTH_REDIRECT_URL", http.StatusServiceUnavailable)
		return
	}
	if len(s.Config.SessionSigningKey) < 16 {
		http.Error(w, "SESSION_SIGNING_KEY must be at least 16 characters", http.StatusServiceUnavailable)
		return
	}
	driveState := r.URL.Query().Get("state")
	fileID, err := firstDriveID(driveState)
	if err != nil {
		http.Error(w, "Drive state parameter is invalid", http.StatusBadRequest)
		return
	}
	token, err := s.readSession(r)
	if err != nil {
		s.beginOAuth(w, r, driveState)
		return
	}
	meta, err := s.Bridge.Drive.Get(r.Context(), token, fileID)
	if err != nil {
		http.Error(w, "Drive file is not accessible", http.StatusBadGateway)
		return
	}
	result, err := s.Bridge.Convert(r.Context(), token, meta)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, result.File.WebViewLink, http.StatusFound)
}

func (s Server) oauthCallback(w http.ResponseWriter, r *http.Request) {
	if s.Config.OAuthClientID == "" || s.Config.OAuthClientSecret == "" {
		http.Error(w, "OAuth client is not configured", http.StatusServiceUnavailable)
		return
	}
	code := r.URL.Query().Get("code")
	wrapped := r.URL.Query().Get("state")
	driveState, ok := s.openSigned(wrapped)
	if !ok || code == "" {
		http.Error(w, "OAuth state is invalid", http.StatusBadRequest)
		return
	}
	token, err := s.exchangeCode(r, code)
	if err != nil {
		s.Log.Error("oauth exchange", "error", err.Error())
		http.Error(w, "OAuth token exchange failed", http.StatusBadGateway)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    s.seal(token),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600,
	})
	http.Redirect(w, r, "/drive/open?state="+url.QueryEscape(driveState), http.StatusFound)
}

func (s Server) beginOAuth(w http.ResponseWriter, r *http.Request, driveState string) {
	values := url.Values{}
	values.Set("client_id", s.Config.OAuthClientID)
	values.Set("redirect_uri", s.Config.OAuthRedirectURL)
	values.Set("response_type", "code")
	values.Set("scope", strings.Join(s.Config.OAuthScopes, " "))
	values.Set("access_type", "online")
	values.Set("state", s.seal(driveState))
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	values.Set("nonce", base64.RawURLEncoding.EncodeToString(nonce))
	http.Redirect(w, r, s.Config.OAuthAuthURL+"?"+values.Encode(), http.StatusFound)
}

func (s Server) exchangeCode(r *http.Request, code string) (string, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", s.Config.OAuthClientID)
	form.Set("client_secret", s.Config.OAuthClientSecret)
	form.Set("redirect_uri", s.Config.OAuthRedirectURL)
	form.Set("grant_type", "authorization_code")
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.Config.OAuthTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.Bridge.Drive.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("token endpoint status %s", resp.Status)
	}
	var parsed struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if parsed.AccessToken == "" {
		return "", errors.New("token response did not include an access token")
	}
	return parsed.AccessToken, nil
}

func decodeEvent(r *http.Request) (addon.Event, error) {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return addon.Event{}, err
	}
	var event addon.Event
	if len(bytesTrim(body)) == 0 {
		return event, nil
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return addon.Event{}, err
	}
	return event, nil
}

func bytesTrim(body []byte) []byte {
	return []byte(strings.TrimSpace(string(body)))
}

func firstDriveID(state string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(state)
	}
	if err != nil {
		raw, err = base64.StdEncoding.DecodeString(state)
	}
	if err != nil {
		return "", err
	}
	var parsed struct {
		IDs []string `json:"ids"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if len(parsed.IDs) == 0 || parsed.IDs[0] == "" {
		return "", errors.New("missing file id")
	}
	return parsed.IDs[0], nil
}

func (s Server) seal(payload string) string {
	mac := hmac.New(sha256.New, []byte(s.Config.SessionSigningKey))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) + "." + base64.RawURLEncoding.EncodeToString([]byte(payload))
}

func (s Server) openSigned(value string) (string, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(s.Config.SessionSigningKey))
	_, _ = mac.Write(payload)
	got, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || !hmac.Equal(got, mac.Sum(nil)) {
		return "", false
	}
	return string(payload), true
}

func (s Server) readSession(r *http.Request) (string, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", err
	}
	token, ok := s.openSigned(cookie.Value)
	if !ok || token == "" {
		return "", errors.New("invalid session")
	}
	return token, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(body)
}

// placeholderPNG is a 1x1 transparent PNG so the manifest logo URL responds.
var placeholderPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
	0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
	0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49,
	0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

// ListenAndServe starts the process until the context behind the server is cancelled by the caller.
func ListenAndServe(cfg config.Config, log *slog.Logger) error {
	client := drive.New(cfg.DriveAPIBase, cfg.DriveUploadBase, cfg.HTTPTimeout)
	srv := Server{
		Config: cfg,
		Bridge: bridge.Bridge{Config: cfg, Drive: client, Converter: convert.New(cfg)},
		Rhwp:   rhwp.Runner{Bin: cfg.RhwpBin, Timeout: cfg.RhwpTimeout},
		Log:    log,
	}
	httpServer := &http.Server{Addr: cfg.ListenAddr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Info("listen", "addr", cfg.ListenAddr, "auth", cfg.AuthMode)
	return httpServer.ListenAndServe()
}
