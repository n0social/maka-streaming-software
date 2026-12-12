package gpu

import (
	"strconv"
	"strings"
)

// Option matches Electron GpuOption / settings GPU select (id + label).
type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

var systemDefault = Option{ID: "default", Label: "System default"}

// ListOptions returns GPU choices for the settings video tab (platform-specific enumeration).
func ListOptions() []Option {
	return platformListOptions()
}

// appendVideoControllers maps Win32_VideoController names to options (Electron gpu-info.ts parity).
func appendVideoControllers(options []Option, names []string) []Option {
	index := 0
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		lower := strings.ToLower(name)
		id := "gpu-" + strconv.Itoa(index)
		if strings.Contains(lower, "nvidia") || strings.Contains(lower, "radeon") || strings.Contains(lower, "arc ") {
			id = "discrete"
		}
		if id == "discrete" && hasID(options, "discrete") {
			id = "gpu-" + strconv.Itoa(index)
		}
		options = append(options, Option{ID: id, Label: name})
		index++
	}
	if !hasID(options, "integrated") {
		options = append(options, Option{
			ID:    "integrated",
			Label: "Integrated graphics (when available)",
		})
	}
	return options
}

func baseNonWindows() []Option {
	return []Option{
		systemDefault,
		{ID: "integrated", Label: "Integrated graphics (when available)"},
	}
}

func windowsFallback(options []Option) []Option {
	options = append(options, Option{
		ID:    "discrete",
		Label: "Discrete GPU (detect on next restart)",
	})
	return options
}

func hasID(options []Option, id string) bool {
	for _, o := range options {
		if o.ID == id {
			return true
		}
	}
	return false
}