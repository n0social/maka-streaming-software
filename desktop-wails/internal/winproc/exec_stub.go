//go:build !windows

package winproc

import (
	"context"
	"os/exec"
)

// ApplyNoWindow is a no-op off Windows.
func ApplyNoWindow(cmd *exec.Cmd) {}

// Command wraps exec.Command.
func Command(name string, arg ...string) *exec.Cmd {
	return exec.Command(name, arg...)
}

// CommandContext wraps exec.CommandContext.
func CommandContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, arg...)
}