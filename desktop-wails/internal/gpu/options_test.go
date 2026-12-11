package gpu

import "testing"

func TestAppendVideoControllers_DiscreteDedup(t *testing.T) {
	opts := []Option{systemDefault}
	names := []string{"NVIDIA GeForce RTX", "AMD Radeon RX", "Intel UHD Graphics"}
	got := appendVideoControllers(opts, names)
	if !hasID(got, "discrete") {
		t.Fatal("expected first discrete GPU id discrete")
	}
	if !hasID(got, "gpu-1") {
		t.Fatal("expected second GPU as gpu-1")
	}
	if !hasID(got, "integrated") {
		t.Fatal("expected integrated fallback option")
	}
}

func TestBaseNonWindows(t *testing.T) {
	got := baseNonWindows()
	if len(got) != 2 || got[0].ID != "default" || got[1].ID != "integrated" {
		t.Fatalf("unexpected non-windows options: %+v", got)
	}
}

func TestListOptionsStub(t *testing.T) {
	got := ListOptions()
	if len(got) < 2 {
		t.Fatalf("ListOptions too short: %+v", got)
	}
	if got[0].ID != "default" {
		t.Fatalf("first option: %+v", got[0])
	}
}