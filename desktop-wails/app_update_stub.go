//go:build !windows

package main

import "fmt"

func launchUpdateInstaller(path string) error {
	return fmt.Errorf("in-app installer launch is only supported on Windows (downloaded: %s)", path)
}
