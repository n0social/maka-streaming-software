//go:build windows

package winproc

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestApplyNoWindowSetsCreationFlags(t *testing.T) {
	cmd := Command("cmd.exe", "/c", "exit", "0")
	if cmd.SysProcAttr == nil {
		t.Fatal("expected SysProcAttr")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("HideWindow")
	}
	if cmd.SysProcAttr.CreationFlags&windows.CREATE_NO_WINDOW == 0 {
		t.Fatalf("missing CREATE_NO_WINDOW: %#x", cmd.SysProcAttr.CreationFlags)
	}
}