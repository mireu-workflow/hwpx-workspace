// Package addon builds Google Workspace add-on card responses.
package addon

import (
	"encoding/json"
	"fmt"
	"strings"

	"hwpx-workspace/internal/config"
)

// Event is the subset of a Workspace add-on HTTP event this bridge reads.
type Event struct {
	AuthorizationEventObject struct {
		UserOAuthToken string `json:"userOAuthToken"`
	} `json:"authorizationEventObject"`
	Drive struct {
		SelectedItems []Item `json:"selectedItems"`
	} `json:"drive"`
	Docs struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"docs"`
	CommonEventObject struct {
		HostApp    string                     `json:"hostApp"`
		Parameters map[string]json.RawMessage `json:"parameters"`
	} `json:"commonEventObject"`
}

// Item is a selected Drive file.
type Item struct {
	ID                          string `json:"id"`
	Title                       string `json:"title"`
	MimeType                    string `json:"mimeType"`
	AddonHasFileScopePermission *bool  `json:"addonHasFileScopePermission"`
}

// FileRef is the document the card should act on.
type FileRef struct {
	ID       string
	Title    string
	MimeType string
	HostApp  string
	Granted  bool
}

// Token returns the user OAuth token from the event body.
func (e Event) Token() string {
	return strings.TrimSpace(e.AuthorizationEventObject.UserOAuthToken)
}

// File resolves the active Docs or Drive item.
func (e Event) File() (FileRef, bool) {
	host := strings.ToUpper(e.CommonEventObject.HostApp)
	if e.Docs.ID != "" {
		return FileRef{ID: e.Docs.ID, Title: e.Docs.Title, MimeType: "", HostApp: "DOCS", Granted: true}, true
	}
	if len(e.Drive.SelectedItems) > 0 {
		item := e.Drive.SelectedItems[0]
		granted := item.AddonHasFileScopePermission == nil || *item.AddonHasFileScopePermission
		return FileRef{ID: item.ID, Title: item.Title, MimeType: item.MimeType, HostApp: "DRIVE", Granted: granted}, true
	}
	if id := e.param("fileId"); id != "" {
		return FileRef{ID: id, Title: e.param("title"), MimeType: e.param("mimeType"), HostApp: host, Granted: true}, true
	}
	return FileRef{}, false
}

func (e Event) param(key string) string {
	raw, ok := e.CommonEventObject.Parameters[key]
	if !ok || len(raw) == 0 {
		return ""
	}
	var direct string
	if err := json.Unmarshal(raw, &direct); err == nil {
		return direct
	}
	var wrapped struct {
		String string `json:"string"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		return wrapped.String
	}
	return ""
}

// HomeCard explains the add-on when no file is selected.
func HomeCard(cfg config.Config) map[string]any {
	return card("HWPX Bridge", "Google 문서는 HWPX로 저장하고, HWPX는 Google 문서로 가져옵니다. HWPX 읽기와 쓰기는 rhwp가 담당합니다.", nil)
}

// ActionCard shows the import or export action for one file.
func ActionCard(cfg config.Config, file FileRef) map[string]any {
	if !file.Granted {
		return scopeCard(file)
	}
	label, detail := actionLabel(cfg, file)
	button := map[string]any{
		"text": label,
		"onClick": map[string]any{
			"action": map[string]any{
				"function": strings.TrimRight(cfg.PublicBaseURL, "/") + "/addon/convert",
				"parameters": []map[string]string{
					{"key": "fileId", "value": file.ID},
					{"key": "title", "value": file.Title},
					{"key": "mimeType", "value": file.MimeType},
				},
			},
		},
	}
	return card("HWPX Bridge", detail, []any{button})
}

// ResultCard shows the created Drive file.
func ResultCard(summary, link string) map[string]any {
	buttons := []any{}
	if link != "" {
		buttons = append(buttons, map[string]any{
			"text": "Drive에서 열기",
			"onClick": map[string]any{
				"openLink": map[string]any{"url": link, "openAs": "OVERLAY", "onClose": "NOTHING"},
			},
		})
	}
	return card("HWPX Bridge", summary, buttons)
}

// ErrorCard reports a conversion failure without including tokens.
func ErrorCard(message string) map[string]any {
	return card("HWPX Bridge", message, nil)
}

func scopeCard(file FileRef) map[string]any {
	if strings.EqualFold(file.HostApp, "DOCS") {
		return map[string]any{
			"renderActions": map[string]any{
				"hostAppAction": map[string]any{
					"editor_action": map[string]any{
						"request_file_scope_for_active_document": map[string]any{},
					},
				},
			},
		}
	}
	return map[string]any{
		"renderActions": map[string]any{
			"hostAppAction": map[string]any{
				"driveAction": map[string]any{
					"requestFileScope": map[string]any{"itemId": file.ID},
				},
			},
		},
	}
}

func actionLabel(cfg config.Config, file FileRef) (string, string) {
	switch {
	case cfg.IsHwpx(file.Title, file.MimeType):
		return "Google 문서로 가져오기", "선택한 HWPX를 rhwp로 읽은 뒤 Google 문서를 만듭니다."
	case cfg.IsGoogleDoc(file.MimeType) || strings.EqualFold(file.HostApp, "DOCS"):
		return "HWPX로 내보내기", "이 Google 문서를 DOCX로 받은 뒤 rhwp가 HWPX로 저장합니다."
	default:
		return "변환", "Google 문서 또는 HWPX 파일을 선택하세요."
	}
}

func card(title, text string, buttons []any) map[string]any {
	widgets := []any{map[string]any{"textParagraph": map[string]any{"text": text}}}
	if len(buttons) > 0 {
		widgets = append(widgets, map[string]any{"buttonList": map[string]any{"buttons": buttons}})
	}
	return map[string]any{
		"renderActions": map[string]any{
			"action": map[string]any{
				"navigations": []any{
					map[string]any{
						"pushCard": map[string]any{
							"header":   map[string]any{"title": title},
							"sections": []any{map[string]any{"widgets": widgets}},
						},
					},
				},
			},
		},
	}
}

// Manifest is the HTTP deployment document for the Workspace Marketplace SDK.
func Manifest(cfg config.Config) ([]byte, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("PUBLIC_BASE_URL is required to render the manifest")
	}
	logo := strings.TrimSpace(cfg.LogoURL)
	if logo == "" {
		logo = base + "/logo"
	}
	body := map[string]any{
		"oauthScopes": cfg.OAuthScopes,
		"addOns": map[string]any{
			"common": map[string]any{
				"name":    "HWPX Bridge",
				"logoUrl": logo,
				"homepageTrigger": map[string]any{
					"runFunction": base + "/addon/home",
				},
			},
			"drive": map[string]any{
				"homepageTrigger":        map[string]any{"runFunction": base + "/addon/drive"},
				"onItemsSelectedTrigger": map[string]any{"runFunction": base + "/addon/drive"},
			},
			"docs": map[string]any{
				"homepageTrigger": map[string]any{"runFunction": base + "/addon/docs"},
				"onFileScopeGrantedTrigger": map[string]any{
					"runFunction": base + "/addon/docs",
				},
			},
			"httpOptions": map[string]any{
				"authorizationHeader":            "SYSTEM_ID_TOKEN",
				"granularOauthPermissionSupport": "OPT_IN",
			},
		},
	}
	return json.MarshalIndent(body, "", "  ")
}
