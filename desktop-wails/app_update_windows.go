//go:build windows

package main

import (
	"os/exec"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/winproc"
)

func launchUpdateInstaller(path string) error {
	cmd := exec.Command(path, "/S")
	winproc.ApplyNoWindow(cmd)
	return cmd.Start()
}
