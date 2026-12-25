package main

import (
	"fmt"
	"log/slog"
	"os"

	"hwpx-workspace/internal/config"
	"hwpx-workspace/internal/convert"
	"hwpx-workspace/internal/httpserver"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: hwpxbridge serve | manifest | convert --direction docx-to-hwpx|hwpx-to-docx --input PATH --output PATH\n")
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(2)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "serve":
		if err := httpserver.ListenAndServe(cfg, log); err != nil {
			log.Error("server stopped", "error", err.Error())
			os.Exit(1)
		}
	case "manifest":
		body, err := manifest(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "manifest: %v\n", err)
			os.Exit(2)
		}
		os.Stdout.Write(body)
		os.Stdout.Write([]byte("\n"))
	case "convert":
		if err := runConvert(cfg, os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "convert: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func runConvert(cfg config.Config, args []string) error {
	direction, input, output := "", "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--direction":
			i++
			if i >= len(args) {
				return fmt.Errorf("--direction needs a value")
			}
			direction = args[i]
		case "--input":
			i++
			if i >= len(args) {
				return fmt.Errorf("--input needs a value")
			}
			input = args[i]
		case "--output":
			i++
			if i >= len(args) {
				return fmt.Errorf("--output needs a value")
			}
			output = args[i]
		default:
			return fmt.Errorf("unknown argument %s", args[i])
		}
	}
	if direction == "" || input == "" || output == "" {
		return fmt.Errorf("convert requires --direction, --input, and --output")
	}
	raw, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	svc := convert.New(cfg)
	var converted []byte
	switch direction {
	case "docx-to-hwpx":
		converted, err = svc.DocxToHWPX(contextBackground(), raw)
	case "hwpx-to-docx":
		converted, err = svc.HWPXToDocx(contextBackground(), raw)
	default:
		return fmt.Errorf("direction must be docx-to-hwpx or hwpx-to-docx")
	}
	if err != nil {
		return err
	}
	return os.WriteFile(output, converted, 0o600)
}

func manifest(cfg config.Config) ([]byte, error) {
	return httpserverManifest(cfg)
}
