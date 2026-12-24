//go:build !windows

package main

func runIfWindowsService() bool {
	return false
}
