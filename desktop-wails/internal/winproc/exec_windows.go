//go:build windows

package winproc

import (
	"context"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// ApplyNoWindow prevents console flashes from child processes (matches Electron CREATE_NO_WINDOW).
func ApplyNoWindow(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
}

// Command is exec.Command with ApplyNoWindow.
func Command(name string, arg ...string) *exec.Cmd {
	cmd := exec.Command(name, arg...)
	ApplyNoWindow(cmd)
	return cmd
}

// CommandContext is exec.CommandContext with ApplyNoWindow.
func CommandContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, arg...)
	ApplyNoWindow(cmd)
	return cmd
}