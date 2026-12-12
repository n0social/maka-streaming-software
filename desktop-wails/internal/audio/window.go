package audio

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	workerReadyLine      = "WINDOW_AUDIO_READY"
	workerErrorPrefix    = "WINDOW_AUDIO_ERROR "
	workerReadyTimeout   = 8 * time.Second
	captureFailMessage   = "Could not capture that window’s audio."
	unavailableMessage   = "Window audio capture is unavailable in this build."
	nonWindowsMessage    = "Game audio follows a window on Windows."
	pickWindowMessage    = "Pick a gameplay window for game audio."
	pidNotFoundMessage   = "Could not find the app for that window."
	maxPcmFrameSizeBytes = 8 * 1024 * 1024
)

// StartResult matches Electron window-audio:start JSON.
type StartResult struct {
	Ok      bool   `json:"ok"`
	Session int    `json:"session,omitempty"`
	Message string `json:"message,omitempty"`
}

// PcmEvent matches main → renderer window-audio:pcm payload.
type PcmEvent struct {
	Session int    `json:"session"`
	Pcm     []byte `json:"pcm"`
}

// WindowService mirrors src/main/window-process-audio.ts (Windows + loopback-capture).
type WindowService struct {
	mu      sync.Mutex
	session int
	cmd     *exec.Cmd
	cancel  context.CancelFunc
	emit    func(PcmEvent)
}

func NewWindowService(emit func(PcmEvent)) *WindowService {
	if emit == nil {
		emit = func(PcmEvent) {}
	}
	return &WindowService{emit: emit}
}

func (s *WindowService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.session++
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	s.cmd = nil
}

func (s *WindowService) Start(sourceID string) StartResult {
	s.Stop()
	if !platformIsWindows() {
		return StartResult{Ok: false, Message: nonWindowsMessage}
	}
	hwnd, ok := windowHandleFromCaptureSourceID(sourceID)
	if !ok {
		return StartResult{Ok: false, Message: pickWindowMessage}
	}
	pid, err := pidForWindowHandle(hwnd)
	if err != nil || pid <= 0 {
		return StartResult{Ok: false, Message: pidNotFoundMessage}
	}
	layout, err := resolveWorkerLayout()
	if err != nil {
		return StartResult{Ok: false, Message: unavailableMessage}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	active := s.session + 1
	s.session = active

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	cmd := exec.CommandContext(ctx, resolveNodeBin(), layout.script, strconv.Itoa(pid))
	cmd.Dir = layout.cwd
	cmd.Env = append(os.Environ(), nodePathEnv(layout.nodeModules))
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return StartResult{Ok: false, Message: err.Error()}
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return StartResult{Ok: false, Message: err.Error()}
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return StartResult{Ok: false, Message: captureFailMessage}
	}
	if msg, ok := waitWorkerReady(stderr, cmd, workerReadyTimeout); !ok {
		cancel()
		_ = cmd.Process.Kill()
		if msg == "" {
			msg = captureFailMessage
		}
		return StartResult{Ok: false, Message: msg}
	}
	s.cmd = cmd
	go s.pumpPCM(stdout, cmd, active, cancel)
	return StartResult{Ok: true, Session: active}
}

func reapWorker(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	_ = cmd.Wait()
}

func waitWorkerReady(stderr io.Reader, cmd *exec.Cmd, timeout time.Duration) (message string, ok bool) {
	type outcome struct {
		ready   bool
		message string
	}
	ch := make(chan outcome, 1)
	go func() {
		br := bufio.NewReader(stderr)
		for {
			line, err := br.ReadString('\n')
			if err != nil && len(line) == 0 {
				_ = cmd.Wait()
				ch <- outcome{message: captureFailMessage}
				return
			}
			line = strings.TrimSpace(line)
			switch {
			case line == workerReadyLine:
				go func() { _, _ = io.Copy(os.Stderr, stderr) }()
				ch <- outcome{ready: true}
				return
			case strings.HasPrefix(line, workerErrorPrefix):
				ch <- outcome{message: strings.TrimPrefix(line, workerErrorPrefix)}
				return
			case strings.HasPrefix(line, "loopback-capture unavailable:"):
				ch <- outcome{message: unavailableMessage}
				return
			}
			if err != nil {
				_ = cmd.Wait()
				ch <- outcome{message: captureFailMessage}
				return
			}
		}
	}()
	select {
	case o := <-ch:
		return o.message, o.ready
	case <-time.After(timeout):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		reapWorker(cmd)
		return captureFailMessage, false
	}
}

func (s *WindowService) pumpPCM(r io.Reader, cmd *exec.Cmd, session int, cancel context.CancelFunc) {
	defer cancel()
	defer func() {
		s.mu.Lock()
		if s.cmd == cmd {
			s.cmd = nil
		}
		s.mu.Unlock()
		reapWorker(cmd)
	}()
	br := bufio.NewReader(r)
	for {
		pcm, err := readPcmFrameFromBuf(br)
		if err != nil {
			return
		}
		s.mu.Lock()
		stale := session != s.session
		s.mu.Unlock()
		if stale {
			return
		}
		s.emit(PcmEvent{Session: session, Pcm: pcm})
	}
}

func readPcmFrame(r io.Reader) ([]byte, error) {
	return readPcmFrameFromBuf(bufio.NewReader(r))
}

func readPcmFrameFromBuf(br *bufio.Reader) ([]byte, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(br, lenBuf[:]); err != nil {
		return nil, err
	}
	n := int(uint32(lenBuf[0]) | uint32(lenBuf[1])<<8 | uint32(lenBuf[2])<<16 | uint32(lenBuf[3])<<24)
	if n <= 0 || n > maxPcmFrameSizeBytes {
		return nil, fmt.Errorf("invalid pcm frame size %d", n)
	}
	pcm := make([]byte, n)
	if _, err := io.ReadFull(br, pcm); err != nil {
		return nil, err
	}
	return pcm, nil
}

func windowHandleFromCaptureSourceID(sourceID string) (uintptr, bool) {
	parts := strings.Split(sourceID, ":")
	if len(parts) < 2 || parts[0] != "window" {
		return 0, false
	}
	if parts[1] == "" || parts[1] == "0" {
		return 0, false
	}
	hwnd, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil || hwnd == 0 {
		return 0, false
	}
	return uintptr(hwnd), true
}

type workerLayout struct {
	script       string
	cwd          string
	nodeModules  string
}

func resolveWorkerLayout() (workerLayout, error) {
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Clean(filepath.Dir(exe))
		script := filepath.Join(exeDir, "window-audio", "window-audio-worker.mjs")
		modules := filepath.Join(exeDir, "window-audio", "node_modules")
		if fileExists(script) && dirExists(filepath.Join(modules, "loopback-capture")) {
			return workerLayout{script: script, cwd: exeDir, nodeModules: modules}, nil
		}
	}
	for _, root := range candidateRepoRoots() {
		root = filepath.Clean(root)
		script := filepath.Join(root, "desktop-wails", "scripts", "window-audio-worker.mjs")
		modules := filepath.Join(root, "node_modules")
		if fileExists(script) && dirExists(filepath.Join(modules, "loopback-capture")) {
			return workerLayout{
				script:      script,
				cwd:         root,
				nodeModules: modules,
			}, nil
		}
	}
	return workerLayout{}, fmt.Errorf("window-audio-worker.mjs not found")
}

func candidateRepoRoots() []string {
	var candidates []string
	if root := os.Getenv("MAKA_REPO_ROOT"); root != "" {
		candidates = append(candidates, root)
	}
	if wd, err := os.Getwd(); err == nil {
		dir := filepath.Clean(wd)
		for i := 0; i < 8; i++ {
			candidates = append(candidates, dir)
			dir = filepath.Clean(filepath.Join(dir, ".."))
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Clean(filepath.Dir(exe))
		for i := 0; i < 6; i++ {
			candidates = append(candidates, dir)
			dir = filepath.Clean(filepath.Join(dir, ".."))
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, root := range candidates {
		root = filepath.Clean(root)
		if seen[root] {
			continue
		}
		seen[root] = true
		out = append(out, root)
	}
	return out
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func resolveNodeBin() string {
	if exe, err := os.Executable(); err == nil {
		bundled := filepath.Join(filepath.Dir(exe), "node", "node.exe")
		if fileExists(bundled) {
			return bundled
		}
	}
	for _, name := range []string{"node", "node.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return "node"
}

func nodePathEnv(nodeModulesRoot string) string {
	return "NODE_PATH=" + nodeModulesRoot
}