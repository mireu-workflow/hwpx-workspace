// Package config loads the Marketplace bridge settings from a YAML file and environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// HMLProfile is the HWPML 2.91 subset handed to rhwp.
type HMLProfile struct {
	Version        string `yaml:"version"`
	SubVersion     string `yaml:"subVersion"`
	HangulFont     string `yaml:"hangulFont"`
	LatinFont      string `yaml:"latinFont"`
	LangID         string `yaml:"langId"`
	CharHeight     int    `yaml:"charHeight"`
	Heading1Height int    `yaml:"heading1Height"`
	Heading2Height int    `yaml:"heading2Height"`
	Heading3Height int    `yaml:"heading3Height"`
	PageWidth      int    `yaml:"pageWidth"`
	PageHeight     int    `yaml:"pageHeight"`
	MarginLeft     int    `yaml:"marginLeft"`
	MarginRight    int    `yaml:"marginRight"`
	MarginTop      int    `yaml:"marginTop"`
	MarginBottom   int    `yaml:"marginBottom"`
	MarginHeader   int    `yaml:"marginHeader"`
	MarginFooter   int    `yaml:"marginFooter"`
	LineSpacing    int    `yaml:"lineSpacing"`
	ShadeNone      string `yaml:"shadeNone"`
}

// Config is the process configuration. Secrets come from the environment.
type Config struct {
	ListenAddr             string        `yaml:"listenAddr"`
	PublicBaseURL          string        `yaml:"publicBaseURL"`
	AddonAudience          string        `yaml:"addonAudience"`
	LogoURL                string        `yaml:"logoURL"`
	RhwpBin                string        `yaml:"rhwpBin"`
	RhwpTimeout            time.Duration `yaml:"rhwpTimeout"`
	AuthMode               string        `yaml:"authMode"`
	ExpectedServiceAccount string        `yaml:"expectedServiceAccount"`
	SessionSigningKey      string        `yaml:"-"`
	OAuthClientID          string        `yaml:"-"`
	OAuthClientSecret      string        `yaml:"-"`
	OAuthRedirectURL       string        `yaml:"oauthRedirectURL"`
	OAuthAuthURL           string        `yaml:"oauthAuthURL"`
	OAuthTokenURL          string        `yaml:"oauthTokenURL"`
	DriveAPIBase           string        `yaml:"driveAPIBase"`
	DriveUploadBase        string        `yaml:"driveUploadBase"`
	DocsMIME               string        `yaml:"docsMime"`
	DocxMIME               string        `yaml:"docxMime"`
	HwpxMIME               string        `yaml:"hwpxMime"`
	HwpxExtraMIMEs         []string      `yaml:"hwpxExtraMimes"`
	HwpxExtension          string        `yaml:"hwpxExtension"`
	HmlExtension           string        `yaml:"hmlExtension"`
	DocxExtension          string        `yaml:"docxExtension"`
	TempPrefix             string        `yaml:"tempPrefix"`
	LogLevel               string        `yaml:"logLevel"`
	OAuthScopes            []string      `yaml:"oauthScopes"`
	HTTPTimeout            time.Duration `yaml:"httpTimeout"`
	HML                    HMLProfile    `yaml:"hml"`
}

// Load reads CONFIG_PATH when it is set, then applies environment overrides.
func Load() (Config, error) {
	cfg := defaults()
	if path := strings.TrimSpace(os.Getenv("CONFIG_PATH")); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config: %w", err)
		}
	}
	applyEnv(&cfg)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func defaults() Config {
	return Config{
		ListenAddr:      ":8080",
		RhwpBin:         "rhwp",
		RhwpTimeout:     120 * time.Second,
		AuthMode:        "iam",
		OAuthAuthURL:    "https://accounts.google.com/o/oauth2/v2/auth",
		OAuthTokenURL:   "https://oauth2.googleapis.com/token",
		DriveAPIBase:    "https://www.googleapis.com/drive/v3",
		DriveUploadBase: "https://www.googleapis.com/upload/drive/v3",
		DocsMIME:        "application/vnd.google-apps.document",
		DocxMIME:        "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		HwpxMIME:        "application/vnd.hancom.hwpx",
		HwpxExtraMIMEs: []string{
			"application/haansofthwpx",
			"application/x-hwpx",
			"application/hwp+zip",
		},
		HwpxExtension: ".hwpx",
		HmlExtension:  ".hml",
		DocxExtension: ".docx",
		TempPrefix:    "hwpxbridge-",
		LogLevel:      "info",
		OAuthScopes: []string{
			"https://www.googleapis.com/auth/drive.file",
			"https://www.googleapis.com/auth/drive.install",
		},
		HTTPTimeout: 60 * time.Second,
		HML: HMLProfile{
			Version:        "2.91",
			SubVersion:     "10.0.0.0",
			HangulFont:     "함초롬돋움",
			LatinFont:      "함초롬돋움",
			LangID:         "1042",
			CharHeight:     1000,
			Heading1Height: 1600,
			Heading2Height: 1400,
			Heading3Height: 1200,
			PageWidth:      59528,
			PageHeight:     84188,
			MarginLeft:     8504,
			MarginRight:    8504,
			MarginTop:      5668,
			MarginBottom:   4252,
			MarginHeader:   4252,
			MarginFooter:   4252,
			LineSpacing:    160,
			ShadeNone:      "4294967295",
		},
	}
}

func applyEnv(cfg *Config) {
	setString(&cfg.ListenAddr, "LISTEN_ADDR")
	if strings.TrimSpace(os.Getenv("LISTEN_ADDR")) == "" {
		if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
			cfg.ListenAddr = ":" + port
		}
	}
	setString(&cfg.PublicBaseURL, "PUBLIC_BASE_URL")
	setString(&cfg.AddonAudience, "ADDON_AUDIENCE")
	setString(&cfg.LogoURL, "LOGO_URL")
	setString(&cfg.RhwpBin, "RHWP_BIN")
	setDuration(&cfg.RhwpTimeout, "RHWP_TIMEOUT")
	setString(&cfg.AuthMode, "AUTH_MODE")
	setString(&cfg.ExpectedServiceAccount, "EXPECTED_SERVICE_ACCOUNT")
	setString(&cfg.SessionSigningKey, "SESSION_SIGNING_KEY")
	setString(&cfg.OAuthClientID, "OAUTH_CLIENT_ID")
	setString(&cfg.OAuthClientSecret, "OAUTH_CLIENT_SECRET")
	setString(&cfg.OAuthRedirectURL, "OAUTH_REDIRECT_URL")
	setString(&cfg.OAuthAuthURL, "OAUTH_AUTH_URL")
	setString(&cfg.OAuthTokenURL, "OAUTH_TOKEN_URL")
	setString(&cfg.DriveAPIBase, "DRIVE_API_BASE")
	setString(&cfg.DriveUploadBase, "DRIVE_UPLOAD_BASE")
	setString(&cfg.DocsMIME, "DOCS_MIME")
	setString(&cfg.DocxMIME, "DOCX_MIME")
	setString(&cfg.HwpxMIME, "HWPX_MIME")
	setString(&cfg.HwpxExtension, "HWPX_EXTENSION")
	setString(&cfg.HmlExtension, "HML_EXTENSION")
	setString(&cfg.DocxExtension, "DOCX_EXTENSION")
	setString(&cfg.TempPrefix, "TEMP_PREFIX")
	setString(&cfg.LogLevel, "LOG_LEVEL")
	setDuration(&cfg.HTTPTimeout, "HTTP_TIMEOUT")
	if raw := strings.TrimSpace(os.Getenv("OAUTH_SCOPES")); raw != "" {
		cfg.OAuthScopes = splitCSV(raw)
	}
	if raw := strings.TrimSpace(os.Getenv("HWPX_EXTRA_MIMES")); raw != "" {
		cfg.HwpxExtraMIMEs = splitCSV(raw)
	}
	setString(&cfg.HML.Version, "HML_VERSION")
	setString(&cfg.HML.SubVersion, "HML_SUB_VERSION")
	setString(&cfg.HML.HangulFont, "HML_HANGUL_FONT")
	setString(&cfg.HML.LatinFont, "HML_LATIN_FONT")
	setString(&cfg.HML.LangID, "HML_LANG_ID")
	setInt(&cfg.HML.CharHeight, "HML_CHAR_HEIGHT")
	setInt(&cfg.HML.Heading1Height, "HML_HEADING1_HEIGHT")
	setInt(&cfg.HML.Heading2Height, "HML_HEADING2_HEIGHT")
	setInt(&cfg.HML.Heading3Height, "HML_HEADING3_HEIGHT")
	setInt(&cfg.HML.PageWidth, "HML_PAGE_WIDTH")
	setInt(&cfg.HML.PageHeight, "HML_PAGE_HEIGHT")
	setInt(&cfg.HML.MarginLeft, "HML_MARGIN_LEFT")
	setInt(&cfg.HML.MarginRight, "HML_MARGIN_RIGHT")
	setInt(&cfg.HML.MarginTop, "HML_MARGIN_TOP")
	setInt(&cfg.HML.MarginBottom, "HML_MARGIN_BOTTOM")
	setInt(&cfg.HML.MarginHeader, "HML_MARGIN_HEADER")
	setInt(&cfg.HML.MarginFooter, "HML_MARGIN_FOOTER")
	setInt(&cfg.HML.LineSpacing, "HML_LINE_SPACING")
	setString(&cfg.HML.ShadeNone, "HML_SHADE_NONE")
}

// Validate checks the fields required for every process mode.
func (c Config) Validate() error {
	if strings.TrimSpace(c.ListenAddr) == "" {
		return fmt.Errorf("listenAddr is required")
	}
	if strings.TrimSpace(c.RhwpBin) == "" {
		return fmt.Errorf("rhwpBin is required")
	}
	if c.RhwpTimeout <= 0 {
		return fmt.Errorf("rhwpTimeout must be positive")
	}
	switch c.AuthMode {
	case "iam", "off":
	default:
		return fmt.Errorf("authMode must be iam or off")
	}
	for _, field := range []struct{ name, value string }{
		{"docsMime", c.DocsMIME},
		{"docxMime", c.DocxMIME},
		{"hwpxMime", c.HwpxMIME},
		{"driveAPIBase", c.DriveAPIBase},
		{"driveUploadBase", c.DriveUploadBase},
		{"oauthAuthURL", c.OAuthAuthURL},
		{"oauthTokenURL", c.OAuthTokenURL},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s is required", field.name)
		}
	}
	if c.HML.CharHeight <= 0 || c.HML.PageWidth <= 0 || c.HML.PageHeight <= 0 {
		return fmt.Errorf("hml page and character size must be positive")
	}
	if strings.TrimSpace(c.HML.Version) == "" || strings.TrimSpace(c.HML.HangulFont) == "" {
		return fmt.Errorf("hml version and hangul font are required")
	}
	return nil
}

// IsHwpx reports whether a Drive file should be imported through rhwp.
func (c Config) IsHwpx(name, mime string) bool {
	mime = strings.ToLower(strings.TrimSpace(mime))
	if mime == strings.ToLower(c.HwpxMIME) {
		return true
	}
	for _, extra := range c.HwpxExtraMIMEs {
		if mime == strings.ToLower(strings.TrimSpace(extra)) {
			return true
		}
	}
	return strings.HasSuffix(strings.ToLower(name), strings.ToLower(c.HwpxExtension))
}

// IsGoogleDoc reports whether a Drive file should be exported to HWPX.
func (c Config) IsGoogleDoc(mime string) bool {
	return strings.EqualFold(strings.TrimSpace(mime), c.DocsMIME)
}

func setString(dst *string, key string) {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		*dst = value
	}
}

func setInt(dst *int, key string) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return
	}
	parsed, err := strconv.Atoi(value)
	if err == nil {
		*dst = parsed
	}
}

func setDuration(dst *time.Duration, key string) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return
	}
	parsed, err := time.ParseDuration(value)
	if err == nil {
		*dst = parsed
	}
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
