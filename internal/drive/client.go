// Package drive calls the Google Drive REST API with a user OAuth token.
package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

// File is the Drive metadata this bridge uses.
type File struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	MimeType    string   `json:"mimeType"`
	Parents     []string `json:"parents"`
	WebViewLink string   `json:"webViewLink"`
}

// Client talks to Drive.
type Client struct {
	APIBase    string
	UploadBase string
	HTTP       *http.Client
}

// New returns a client with the given timeout.
func New(apiBase, uploadBase string, timeout time.Duration) *Client {
	return &Client{
		APIBase:    strings.TrimRight(apiBase, "/"),
		UploadBase: strings.TrimRight(uploadBase, "/"),
		HTTP:       &http.Client{Timeout: timeout},
	}
}

// Get returns file metadata.
func (c *Client) Get(ctx context.Context, token, fileID string) (File, error) {
	endpoint := c.APIBase + "/files/" + url.PathEscape(fileID) + "?fields=" + url.QueryEscape("id,name,mimeType,parents,webViewLink")
	var file File
	if err := c.doJSON(ctx, token, http.MethodGet, endpoint, nil, "", &file); err != nil {
		return File{}, err
	}
	return file, nil
}

// Download returns the raw bytes of a binary Drive file.
func (c *Client) Download(ctx context.Context, token, fileID string) ([]byte, error) {
	endpoint := c.APIBase + "/files/" + url.PathEscape(fileID) + "?alt=media"
	return c.doBytes(ctx, token, http.MethodGet, endpoint, nil, "")
}

// Export converts a Google Docs file to the requested MIME type.
func (c *Client) Export(ctx context.Context, token, fileID, mime string) ([]byte, error) {
	endpoint := c.APIBase + "/files/" + url.PathEscape(fileID) + "/export?mimeType=" + url.QueryEscape(mime)
	return c.doBytes(ctx, token, http.MethodGet, endpoint, nil, "")
}

// Create uploads bytes and returns the new file.
func (c *Client) Create(ctx context.Context, token string, meta File, mediaType string, data []byte) (File, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	metaPart, err := writer.CreatePart(partHeader("application/json; charset=UTF-8"))
	if err != nil {
		return File{}, err
	}
	payload, err := json.Marshal(struct {
		Name     string   `json:"name"`
		MimeType string   `json:"mimeType"`
		Parents  []string `json:"parents,omitempty"`
	}{Name: meta.Name, MimeType: meta.MimeType, Parents: meta.Parents})
	if err != nil {
		return File{}, err
	}
	if _, err := metaPart.Write(payload); err != nil {
		return File{}, err
	}
	media, err := writer.CreatePart(partHeader(mediaType))
	if err != nil {
		return File{}, err
	}
	if _, err := media.Write(data); err != nil {
		return File{}, err
	}
	if err := writer.Close(); err != nil {
		return File{}, err
	}
	endpoint := c.UploadBase + "/files?uploadType=multipart&fields=" + url.QueryEscape("id,name,mimeType,webViewLink")
	var created File
	if err := c.doJSON(ctx, token, http.MethodPost, endpoint, body.Bytes(), writer.FormDataContentType(), &created); err != nil {
		return File{}, err
	}
	return created, nil
}

func partHeader(contentType string) textproto.MIMEHeader {
	return textproto.MIMEHeader{"Content-Type": {contentType}}
}

func (c *Client) doBytes(ctx context.Context, token, method, endpoint string, body []byte, contentType string) ([]byte, error) {
	resp, err := c.request(ctx, token, method, endpoint, body, contentType)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("drive %s: %s", resp.Status, clip(payload))
	}
	return payload, nil
}

func (c *Client) doJSON(ctx context.Context, token, method, endpoint string, body []byte, contentType string, dest any) error {
	payload, err := c.doBytes(ctx, token, method, endpoint, body, contentType)
	if err != nil {
		return err
	}
	if dest == nil || len(payload) == 0 {
		return nil
	}
	if err := json.Unmarshal(payload, dest); err != nil {
		return fmt.Errorf("decode drive response: %w", err)
	}
	return nil
}

func (c *Client) request(ctx context.Context, token, method, endpoint string, body []byte, contentType string) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("missing user OAuth token")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.HTTP.Do(req)
}

func clip(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}
