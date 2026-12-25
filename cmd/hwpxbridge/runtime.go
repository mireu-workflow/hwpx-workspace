package main

import (
	"context"

	"hwpx-workspace/internal/addon"
	"hwpx-workspace/internal/config"
)

func contextBackground() context.Context {
	return context.Background()
}

func httpserverManifest(cfg config.Config) ([]byte, error) {
	return addon.Manifest(cfg)
}
