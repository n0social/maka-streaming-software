package updater

import "testing"

func TestTagVersion(t *testing.T) {
	v, ok := TagVersion("makalight-v0.1.5")
	if !ok || v != "0.1.5" {
		t.Fatalf("got %q %v", v, ok)
	}
}

func TestCompare(t *testing.T) {
	if Compare("0.1.5", "0.1.4") != 1 {
		t.Fatal()
	}
}
