//go:build !windows

package gpu

// platformListOptions — non-Windows dev/CI: system default + integrated stub (Electron non-win32).
func platformListOptions() []Option {
	return baseNonWindows()
}