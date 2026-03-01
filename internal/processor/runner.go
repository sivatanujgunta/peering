package processor

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// ExecRunner is the real CommandRunner using os/exec.
type ExecRunner struct{}

// Run executes a command with context and returns stderr output.
func (e *ExecRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stderr.String(), fmt.Errorf("%s failed: %w\nstderr: %s", name, err, stderr.String())
	}
	return stderr.String(), nil
}
