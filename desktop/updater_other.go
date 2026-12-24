//go:build !windows

package main

import "fmt"

func launchVerifiedInstaller(installerPath string) error {
	return fmt.Errorf("NSIS installer launch is only supported on Windows")
}
