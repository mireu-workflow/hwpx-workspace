package addon_test

import (
	"encoding/json"
	"strings"
	"testing"

	"hwpx-workspace/internal/addon"
	"hwpx-workspace/internal/config"
)

func TestManifestAndCards(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://bridge.example.com")
	t.Setenv("AUTH_MODE", "off")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := addon.Manifest(cfg)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{"/addon/drive", "/addon/docs", "/addon/home", "drive.file"} {
		if !strings.Contains(text, want) {
			t.Fatalf("manifest missing %s", want)
		}
	}
	card := addon.ActionCard(cfg, addon.FileRef{ID: "abc", Title: "note.hwpx", MimeType: cfg.HwpxMIME, HostApp: "DRIVE", Granted: true})
	encoded, _ := json.Marshal(card)
	if !strings.Contains(string(encoded), "/addon/convert") || !strings.Contains(string(encoded), "가져오기") {
		t.Fatalf("card = %s", encoded)
	}
	scope := addon.ActionCard(cfg, addon.FileRef{ID: "abc", HostApp: "DRIVE", Granted: false})
	encoded, _ = json.Marshal(scope)
	if !strings.Contains(string(encoded), "requestFileScope") {
		t.Fatalf("scope card = %s", encoded)
	}
}
