//go:build windows

package relay

import (
	"os/exec"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/winproc"
)

func configureRelayChildProcess(cmd *exec.Cmd) {
	winproc.ApplyNoWindow(cmd)
}