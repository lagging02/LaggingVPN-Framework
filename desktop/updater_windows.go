//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// launchVerifiedInstaller starts the SHA-256 verified NSIS Setup executable via System32 shell32.dll.
func launchVerifiedInstaller(installerPath string) error {
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(installerPath)
	if err != nil {
		return err
	}
	workdir, err := windows.UTF16PtrFromString(filepath.Dir(installerPath))
	if err != nil {
		return err
	}

	shell32Sys := windows.NewLazySystemDLL("shell32.dll")
	shellExecute := shell32Sys.NewProc("ShellExecuteW")
	ret, _, callErr := shellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		uintptr(unsafe.Pointer(workdir)),
		1, // SW_SHOWNORMAL
	)
	if ret <= 32 {
		return fmt.Errorf("failed to launch update installer (%v)", callErr)
	}
	return nil
}
