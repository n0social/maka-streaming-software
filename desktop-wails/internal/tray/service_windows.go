//go:build windows

package tray

import (
	"bytes"
	"context"
	"sync"

	"github.com/getlantern/systray"
)

// Service runs a Windows system tray icon (Wails v2 has no built-in tray).
type Service struct {
	ctx context.Context

	mu         sync.Mutex
	ready      bool
	live       bool
	onShow     func()
	onHide     func()
	onQuit     func()
	iconBytes  []byte
	quitItem   *systray.MenuItem
	menuCancel context.CancelFunc
}

func New(iconBytes []byte) *Service {
	return &Service{iconBytes: iconBytes}
}

func (s *Service) Bind(ctx context.Context, onShow, onHide, onQuit func()) {
	s.mu.Lock()
	s.ctx = ctx
	s.onShow = onShow
	s.onHide = onHide
	s.onQuit = onQuit
	s.mu.Unlock()
}

func (s *Service) Ready() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ready
}

func (s *Service) SetLive(live bool) {
	s.mu.Lock()
	s.live = live
	quit := s.quitItem
	liveCopy := live
	s.mu.Unlock()
	if quit != nil {
		if liveCopy {
			quit.SetTitle("Stop & Quit")
		} else {
			quit.SetTitle("Quit")
		}
	}
}

func (s *Service) Start() {
	if len(s.iconBytes) == 0 {
		return
	}
	go systray.Run(s.onReady, s.onExit)
}

func (s *Service) onReady() {
	if len(s.iconBytes) > 0 {
		systray.SetIcon(s.iconBytes)
	}
	systray.SetTooltip("Maka")

	showItem := systray.AddMenuItem("Show Maka", "")
	hideItem := systray.AddMenuItem("Hide to tray", "")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Quit", "")

	s.mu.Lock()
	s.quitItem = quitItem
	live := s.live
	s.ready = true
	s.mu.Unlock()
	if live {
		quitItem.SetTitle("Stop & Quit")
	}

	menuCtx, cancel := context.WithCancel(context.Background())
	s.menuCancel = cancel
	go s.menuLoop(menuCtx, showItem, hideItem, quitItem)
}

func (s *Service) menuLoop(ctx context.Context, showItem, hideItem, quitItem *systray.MenuItem) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-showItem.ClickedCh:
			s.mu.Lock()
			fn := s.onShow
			s.mu.Unlock()
			if fn != nil {
				fn()
			}
		case <-hideItem.ClickedCh:
			s.mu.Lock()
			fn := s.onHide
			s.mu.Unlock()
			if fn != nil {
				fn()
			}
		case <-quitItem.ClickedCh:
			s.mu.Lock()
			fn := s.onQuit
			s.mu.Unlock()
			if fn != nil {
				fn()
			}
			return
		}
	}
}

func (s *Service) onExit() {
	if s.menuCancel != nil {
		s.menuCancel()
	}
	s.mu.Lock()
	s.ready = false
	s.quitItem = nil
	s.mu.Unlock()
}

func (s *Service) Quit() {
	systray.Quit()
}

func (s *Service) RebuildMenu() {
	s.mu.Lock()
	live := s.live
	quit := s.quitItem
	s.mu.Unlock()
	if quit == nil {
		return
	}
	if live {
		quit.SetTitle("Stop & Quit")
	} else {
		quit.SetTitle("Quit")
	}
}

// TrayIconBytes picks the best embedded PNG/ICO bytes for the tray.
func TrayIconBytes(candidates ...[]byte) []byte {
	for _, b := range candidates {
		if len(b) > 0 && looksLikeImage(b) {
			return bytes.Clone(b)
		}
	}
	return nil
}

func looksLikeImage(b []byte) bool {
	if len(b) < 8 {
		return false
	}
	if b[0] == 0x89 && b[1] == 0x50 {
		return true
	}
	if b[0] == 0 && b[1] == 0 && b[2] == 1 && b[3] == 0 {
		return true
	}
	return false
}