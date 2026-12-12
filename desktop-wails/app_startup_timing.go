package main

import "time"

// relayAutoStartSubscribeDelay waits for the WebView to bind relay:update before StartRelay.
const relayAutoStartSubscribeDelay = 150 * time.Millisecond

// updateCheckStartupDelay defers GitHub release polling so WebView2 and relay init win first CPU.
const updateCheckStartupDelay = 4 * time.Second