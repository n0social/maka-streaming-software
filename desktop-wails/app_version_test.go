package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/appmeta"
)

func TestGetVersionInfoUsesMakaLightProductVersion(t *testing.T) {
	app, err := NewApp()
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	info := app.GetVersionInfo()
	embedded := strings.TrimSpace(appmeta.MakaLightProductVersion())
	if embedded == "" {
		t.Fatal("expected embedded MakaLight product version")
	}
	if info.AppVersion != embedded {
		t.Fatalf("AppVersion = %q, want %q", info.AppVersion, embedded)
	}
	if info.AppVersion == "2.8.3" {
		t.Fatal("MakaLight must not report flagship monorepo package.json version")
	}
	if info.ProductName != makaLightProductDisplayName {
		t.Fatalf("ProductName = %q, want %q", info.ProductName, makaLightProductDisplayName)
	}
	raw, err := os.ReadFile(filepath.Join("internal", "appmeta", "product_version.txt"))
	if err != nil {
		t.Fatalf("read product_version.txt: %v", err)
	}
	if strings.TrimSpace(string(raw)) != info.AppVersion {
		t.Fatalf("version drift: txt=%q info=%q", strings.TrimSpace(string(raw)), info.AppVersion)
	}
}
