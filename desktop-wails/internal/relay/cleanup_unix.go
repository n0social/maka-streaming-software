//go:build !windows

package relay

import "context"

func terminateStaleRelayListeners(_ context.Context, _ int) {}