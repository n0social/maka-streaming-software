//go:build !windows

package tray

import "context"

// Service is a no-op off Windows until systray is wired for macOS/Linux CI.
type Service struct{}

func New(_ []byte) *Service { return &Service{} }

func (s *Service) Bind(_ context.Context, _, _, _ func()) {}

func (s *Service) Ready() bool { return false }

func (s *Service) SetLive(_ bool) {}

func (s *Service) Start() {}

func (s *Service) Quit() {}

func (s *Service) RebuildMenu() {}

func TrayIconBytes(candidates ...[]byte) []byte {
	for _, b := range candidates {
		if len(b) > 0 {
			return b
		}
	}
	return nil
}