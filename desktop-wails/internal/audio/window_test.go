package audio

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowHandleFromCaptureSourceID(t *testing.T) {
	hwnd, ok := windowHandleFromCaptureSourceID("window:12345:0")
	if !ok || hwnd != 12345 {
		t.Fatalf("got %v %v", hwnd, ok)
	}
	for _, id := range []string{"screen:0:0", "window:0:0", "window:abc:0", "browser:"} {
		if _, ok := windowHandleFromCaptureSourceID(id); ok {
			t.Fatalf("expected false for %q", id)
		}
	}
}

func TestStartNonWindows(t *testing.T) {
	if platformIsWindows() {
		t.Skip("linux stub")
	}
	svc := NewWindowService(nil)
	res := svc.Start("window:1:0")
	if res.Ok || res.Message != nonWindowsMessage {
		t.Fatalf("%+v", res)
	}
}

func TestStartInvalidSourceMessages(t *testing.T) {
	if !platformIsWindows() {
		t.Skip("windows-only paths")
	}
	svc := NewWindowService(nil)
	res := svc.Start("screen:1:0")
	if res.Ok || res.Message != pickWindowMessage {
		t.Fatalf("screen: %+v", res)
	}
}

func TestReadPcmFrame(t *testing.T) {
	payload := []byte("pcm-bytes")
	var wire bytes.Buffer
	wire.Write([]byte{byte(len(payload)), 0, 0, 0})
	wire.Write(payload)
	got, err := readPcmFrame(bytes.NewReader(wire.Bytes()))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("%v %+v", err, got)
	}
}

func TestReadPcmFrameRejectsOversize(t *testing.T) {
	var wire bytes.Buffer
	wire.Write([]byte{0xff, 0xff, 0xff, 0x7f})
	_, err := readPcmFrame(bytes.NewReader(wire.Bytes()))
	if err == nil {
		t.Fatal("expected oversize error")
	}
}

func TestWaitWorkerReadySignals(t *testing.T) {
	stderr := strings.NewReader("WINDOW_AUDIO_READY\n")
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	msg, ok := waitWorkerReady(stderr, cmd, time.Second)
	if !ok || msg != "" {
		t.Fatalf("ready: ok=%v msg=%q", ok, msg)
	}

	errStderr := strings.NewReader("WINDOW_AUDIO_ERROR device busy\n")
	cmd2 := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd2.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd2.Process.Kill()
		_ = cmd2.Wait()
	}()
	msg, ok = waitWorkerReady(errStderr, cmd2, time.Second)
	if ok || msg != "device busy" {
		t.Fatalf("error: ok=%v msg=%q", ok, msg)
	}

	missing := strings.NewReader("loopback-capture unavailable: Error: Cannot find module\n")
	cmd3 := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd3.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd3.Process.Kill()
		_ = cmd3.Wait()
	}()
	msg, ok = waitWorkerReady(missing, cmd3, time.Second)
	if ok || msg != unavailableMessage {
		t.Fatalf("missing module: ok=%v msg=%q", ok, msg)
	}
}

func TestResolveWorkerLayoutDevTree(t *testing.T) {
	root := findRepoRoot(t)
	t.Setenv("MAKA_REPO_ROOT", root)
	layout, err := resolveWorkerLayout()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "desktop-wails", "scripts", "window-audio-worker.mjs")
	if layout.script != want {
		t.Fatalf("script %q != %q", layout.script, want)
	}
	if !dirExists(filepath.Join(layout.nodeModules, "loopback-capture")) {
		t.Fatalf("missing loopback-capture under %s", layout.nodeModules)
	}
}

func TestPumpPCMEmits(t *testing.T) {
	var captured []byte
	svc := NewWindowService(func(ev PcmEvent) { captured = append(captured, ev.Pcm...) })
	payload := []byte{9, 8, 7}
	var wire bytes.Buffer
	wire.Write([]byte{3, 0, 0, 0})
	wire.Write(payload)
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		svc.pumpPCM(bytes.NewReader(wire.Bytes()), nil, 0, cancel)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("pumpPCM hung")
	}
	if !bytes.Equal(captured, payload) {
		t.Fatalf("pcm %v", captured)
	}
}

func TestElectronParityFailureStrings(t *testing.T) {
	// Locked to src/main/window-process-audio.ts user-facing copy.
	if nonWindowsMessage != "Game audio follows a window on Windows." {
		t.Fatal(nonWindowsMessage)
	}
	if pickWindowMessage != "Pick a gameplay window for game audio." {
		t.Fatal(pickWindowMessage)
	}
	if pidNotFoundMessage != "Could not find the app for that window." {
		t.Fatal(pidNotFoundMessage)
	}
	if unavailableMessage != "Window audio capture is unavailable in this build." {
		t.Fatal(unavailableMessage)
	}
	if captureFailMessage != "Could not capture that window’s audio." {
		t.Fatal(captureFailMessage)
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		p := filepath.Join(dir, "desktop-wails", "scripts", "window-audio-worker.mjs")
		if fileExists(p) {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repo root not found")
	return ""
}