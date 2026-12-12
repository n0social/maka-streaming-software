//go:build windows

package main

import "os/exec"

func launchUpdateInstaller(path string) error {
	return exec.Command(path, "/S").Start()
}
