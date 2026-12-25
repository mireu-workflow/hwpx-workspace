// Package convert bridges Google Docs DOCX and HWPX through rhwp.
package convert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/hml"
	"hwpx-workspace/internal/ooxml"
	"hwpx-workspace/internal/rhwp"
)

// Service converts documents. HWPX serialization always goes through rhwp.
type Service struct {
	Runner  rhwp.Runner
	Profile config.HMLProfile
	Prefix  string
	HMLExt  string
	HWPXExt string
}

// DocxToHWPX writes HWPML and asks rhwp to serialize HWPX.
func (s Service) DocxToHWPX(ctx context.Context, docx []byte) ([]byte, error) {
	doc, err := ooxml.Read(docx)
	if err != nil {
		return nil, err
	}
	markup, err := hml.Write(doc, s.Profile)
	if err != nil {
		return nil, err
	}
	return s.withFiles(ctx, markup, s.ext(s.HMLExt, ".hml"), s.ext(s.HWPXExt, ".hwpx"), func(input, output string) error {
		return s.Runner.ExportHWPX(ctx, input, output)
	})
}

// HWPXToDocx asks rhwp for HWPML, then writes DOCX for Google Docs import.
func (s Service) HWPXToDocx(ctx context.Context, hwpx []byte) ([]byte, error) {
	hmlBytes, err := s.withFiles(ctx, hwpx, s.ext(s.HWPXExt, ".hwpx"), s.ext(s.HMLExt, ".hml"), func(input, output string) error {
		return s.Runner.ExportHML(ctx, input, output)
	})
	if err != nil {
		return nil, err
	}
	doc, err := hml.Read(hmlBytes)
	if err != nil {
		return nil, err
	}
	return ooxml.Write(doc)
}

func (s Service) withFiles(ctx context.Context, input []byte, inputExt, outputExt string, run func(input, output string) error) ([]byte, error) {
	dir, err := os.MkdirTemp("", s.prefix())
	if err != nil {
		return nil, fmt.Errorf("temp dir: %w", err)
	}
	defer os.RemoveAll(dir)
	inPath := filepath.Join(dir, "input"+inputExt)
	outPath := filepath.Join(dir, "output"+outputExt)
	if err := os.WriteFile(inPath, input, 0o600); err != nil {
		return nil, err
	}
	if err := run(inPath, outPath); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		return nil, fmt.Errorf("read rhwp output: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("rhwp wrote an empty file")
	}
	return data, nil
}

func (s Service) prefix() string {
	if s.Prefix == "" {
		return "hwpxbridge-"
	}
	return s.Prefix
}

func (s Service) ext(value, fallback string) string {
	if value == "" {
		return fallback
	}
	if value[0] != '.' {
		return "." + value
	}
	return value
}

// New builds a service from process configuration.
func New(cfg config.Config) Service {
	return Service{
		Runner:  rhwp.Runner{Bin: cfg.RhwpBin, Timeout: cfg.RhwpTimeout},
		Profile: cfg.HML,
		Prefix:  cfg.TempPrefix,
		HMLExt:  cfg.HmlExtension,
		HWPXExt: cfg.HwpxExtension,
	}
}
