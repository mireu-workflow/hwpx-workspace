// Package bridge exports Google Docs to HWPX and imports HWPX as Google Docs.
package bridge

import (
	"context"
	"fmt"
	"path"
	"strings"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/convert"
	"hwpx-workspace/internal/drive"
)

// Bridge connects Drive files to the rhwp conversion service.
type Bridge struct {
	Config    config.Config
	Drive     *drive.Client
	Converter convert.Service
}

// Result is the Drive file created by a conversion.
type Result struct {
	File    drive.File
	Summary string
}

// Convert selects import or export from the source MIME type and name.
func (b Bridge) Convert(ctx context.Context, token string, file drive.File) (Result, error) {
	switch {
	case b.Config.IsGoogleDoc(file.MimeType):
		return b.Export(ctx, token, file)
	case b.Config.IsHwpx(file.Name, file.MimeType):
		return b.Import(ctx, token, file)
	default:
		return Result{}, fmt.Errorf("unsupported file %s (%s)", file.Name, file.MimeType)
	}
}

// Export downloads a Google Doc as DOCX and stores rhwp HWPX beside it.
func (b Bridge) Export(ctx context.Context, token string, file drive.File) (Result, error) {
	docx, err := b.Drive.Export(ctx, token, file.ID, b.Config.DocxMIME)
	if err != nil {
		return Result{}, err
	}
	hwpx, err := b.Converter.DocxToHWPX(ctx, docx)
	if err != nil {
		return Result{}, err
	}
	created, err := b.Drive.Create(ctx, token, drive.File{
		Name:     swapExt(file.Name, b.Config.HwpxExtension),
		MimeType: b.Config.HwpxMIME,
		Parents:  file.Parents,
	}, b.Config.HwpxMIME, hwpx)
	if err != nil {
		return Result{}, err
	}
	return Result{File: created, Summary: "HWPX로 저장했습니다. 변환은 rhwp가 수행했습니다."}, nil
}

// Import downloads HWPX, asks rhwp for HML, and creates a Google Doc.
func (b Bridge) Import(ctx context.Context, token string, file drive.File) (Result, error) {
	raw, err := b.Drive.Download(ctx, token, file.ID)
	if err != nil {
		return Result{}, err
	}
	docx, err := b.Converter.HWPXToDocx(ctx, raw)
	if err != nil {
		return Result{}, err
	}
	created, err := b.Drive.Create(ctx, token, drive.File{
		Name:     swapExt(file.Name, b.Config.DocxExtension),
		MimeType: b.Config.DocsMIME,
		Parents:  file.Parents,
	}, b.Config.DocxMIME, docx)
	if err != nil {
		return Result{}, err
	}
	return Result{File: created, Summary: "Google 문서로 가져왔습니다. HWPX 해석은 rhwp가 수행했습니다."}, nil
}

func swapExt(name, ext string) string {
	base := strings.TrimSpace(name)
	if base == "" {
		base = "document"
	}
	stem := strings.TrimSuffix(base, path.Ext(base))
	if stem == "" {
		stem = "document"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return stem + ext
}
