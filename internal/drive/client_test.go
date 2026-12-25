package drive_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hwpx-workspace/internal/drive"
)

func TestExportAndCreate(t *testing.T) {
	var sawAuth bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer test-token") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		sawAuth = true
		switch {
		case strings.Contains(r.URL.Path, "/export"):
			_, _ = io.WriteString(w, "docx-bytes")
		case r.Method == http.MethodPost:
			_, _ = io.WriteString(w, `{"id":"new","name":"note.hwpx","webViewLink":"https://drive.google.com/file/d/new/view"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	client := drive.New(srv.URL, srv.URL, 5*time.Second)
	body, err := client.Export(context.Background(), "test-token", "file", "application/docx")
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "docx-bytes" || !sawAuth {
		t.Fatalf("export = %q auth=%v", body, sawAuth)
	}
	created, err := client.Create(context.Background(), "test-token", drive.File{Name: "note.hwpx", MimeType: "application/vnd.hancom.hwpx"}, "application/vnd.hancom.hwpx", []byte("hwpx"))
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "new" {
		t.Fatalf("created = %+v", created)
	}
}
