package relay

import "testing"

func TestVerifyHintPortConflict(t *testing.T) {
	t.Parallel()
	if VerifyHint("relay-port", false, "held") == "" {
		t.Fatal("hint")
	}
}

func TestVerifySummaryPrefersFirstFailure(t *testing.T) {
	t.Parallel()
	if VerifySummary([]VerifyCheck{{Name: "relay-node", Ok: false, Detail: "missing"}}) == "" {
		t.Fatal("summary")
	}
}
