// Package startuplog records cold-start phases when MAKALIGHT_STARTUP_LOG=1.
package startuplog

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	origin = time.Now()
	mu     sync.Mutex
	lines  []string
)

func enabled() bool {
	return os.Getenv("MAKALIGHT_STARTUP_LOG") == "1"
}

// Mark records a startup phase (elapsed since process origin).
func Mark(label string) {
	if !enabled() {
		return
	}
	elapsed := time.Since(origin)
	line := fmt.Sprintf("%d\t+%.3fs\t%s", time.Now().UnixMilli(), elapsed.Seconds(), label)
	mu.Lock()
	lines = append(lines, line)
	mu.Unlock()
	log.Println("[makalight-startup]", line)
	appendLogFile(line + "\n")
}

func appendLogFile(chunk string) {
	dir, err := logDir()
	if err != nil {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "startup.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(chunk)
}

func logDir() (string, error) {
	if dir := os.Getenv("MAKA_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "logs"), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Maka", "logs"), nil
}

// Lines returns recorded lines (tests).
func Lines() []string {
	mu.Lock()
	defer mu.Unlock()
	out := make([]string, len(lines))
	copy(out, lines)
	return out
}

// Reset clears in-memory lines (tests).
func Reset() {
	mu.Lock()
	lines = nil
	mu.Unlock()
	origin = time.Now()
}