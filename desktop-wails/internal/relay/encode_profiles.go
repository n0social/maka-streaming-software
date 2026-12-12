package relay

type encodeProfileSpec struct {
	ID string
	BitrateMbps, MaxBitrateMbps, KeyframeIntervalSec float64
	RateControl, EncoderPreset string
	BFrames int
}

var encodeProfiles = map[string]encodeProfileSpec{
	"cloud720p30": {"cloud720p30", 2.5, 2.5, 2, "cbr", "ultrafast", 0},
	"720p30":      {"720p30", 3, 3, 2, "cbr", "veryfast", 2},
	"720p60":      {"720p60", 4.5, 4.5, 2, "cbr", "veryfast", 2},
	"1080p30":     {"1080p30", 4.5, 4.5, 2, "cbr", "veryfast", 2},
	"1080p60":     {"1080p60", 6, 6, 2, "cbr", "veryfast", 2},
	"2k60":        {"2k60", 10, 10, 2, "cbr", "fast", 2},
	"4k60":        {"4k60", 16, 16, 2, "cbr", "fast", 2},
}

var legacyProfileMap = map[string]string{"720p": "720p30", "1080p": "1080p60"}

func normalizeEncodeProfileID(stored string) string {
	if stored == "" {
		return "720p30"
	}
	if _, ok := encodeProfiles[stored]; ok {
		return stored
	}
	if mapped, ok := legacyProfileMap[stored]; ok {
		return mapped
	}
	return "720p30"
}

func encodeProfileSpecFor(id string) encodeProfileSpec {
	if spec, ok := encodeProfiles[normalizeEncodeProfileID(id)]; ok {
		return spec
	}
	return encodeProfiles["720p30"]
}
