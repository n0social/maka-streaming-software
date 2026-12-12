package startuplog

import (
	"testing"
)

func TestMarkDisabledByDefault(t *testing.T) {
	Reset()
	t.Setenv("MAKALIGHT_STARTUP_LOG", "")
	Mark("ignored")
	if len(Lines()) != 0 {
		t.Fatalf("expected no lines, got %v", Lines())
	}
}

func TestMarkWhenEnabled(t *testing.T) {
	Reset()
	t.Setenv("MAKALIGHT_STARTUP_LOG", "1")
	Mark("phase-a")
	Mark("phase-b")
	got := Lines()
	if len(got) != 2 {
		t.Fatalf("lines %d", len(got))
	}
	if got[0] == got[1] {
		t.Fatal("expected distinct timestamps")
	}
}