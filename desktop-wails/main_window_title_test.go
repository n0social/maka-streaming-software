package main

import (
	"os"
	"regexp"
	"testing"
)

// Guards readme-hero parity: native shell title should read "Maka Studio", not bare "Maka".
func TestMainWindowTitleIsMakaStudio(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`Title:\s+"Maka Studio"`).Match(src) {
		t.Fatal(`main.go Title must be "Maka Studio" (readme-hero title bar)`)
	}
}