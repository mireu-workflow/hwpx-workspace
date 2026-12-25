// Package rhwp invokes the rhwp CLI. HWPX bytes are produced and consumed only by rhwp.
package rhwp

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"
)

// Runner executes a configured rhwp binary.
type Runner struct {
	Bin     string
	Timeout time.Duration
}

// ExportHWPX runs `rhwp export-hwpx` and leaves the HWPX at output.
func (r Runner) ExportHWPX(ctx context.Context, input, output string) error {
	return r.run(ctx, "export-hwpx", input, output)
}

// ExportHML runs `rhwp export-hml` and leaves the HML at output.
func (r Runner) ExportHML(ctx context.Context, input, output string) error {
	return r.run(ctx, "export-hml", input, "-o", output, "--json")
}

// Version returns `rhwp --version` output.
func (r Runner) Version(ctx context.Context) (string, error) {
	stdout, _, err := r.exec(ctx, "--version")
	if err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(stdout)), nil
}

func (r Runner) run(ctx context.Context, args ...string) error {
	_, stderr, err := r.exec(ctx, args...)
	if err != nil {
		message := string(bytes.TrimSpace(stderr))
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("rhwp %s: %s", args[0], message)
	}
	return nil
}

func (r Runner) exec(ctx context.Context, args ...string) ([]byte, []byte, error) {
	if r.Bin == "" {
		return nil, nil, fmt.Errorf("rhwp binary is not configured")
	}
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.Timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, r.Bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}
