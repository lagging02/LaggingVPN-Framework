//go:build windows

package main

import (
	"errors"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/options"
	"golang.org/x/sys/windows"
)

const (
	appMutexName    = "LaggingVPNAppMutex"
	trayWindowClass = "LaggingVPNTrayWindowClass"
	trayWindowTitle = "LaggingVPNTray"
	wmShowApp       = wmUser + 2
	msgfltAllow     = 1
)

var (
	procFindWindowW                 = user32.NewProc("FindWindowW")
	procGetWindowThreadProcessId    = user32.NewProc("GetWindowThreadProcessId")
	procAllowSetForegroundWindow    = user32.NewProc("AllowSetForegroundWindow")
	procChangeWindowMessageFilterEx = user32.NewProc("ChangeWindowMessageFilterEx")
)

func acquireNamedMutex(name string) (release func(), alreadyRunning bool, err error) {
	mName, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return func() {}, false, err
	}
	h, err := windows.CreateMutex(nil, false, mName)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return nil, true, nil
	}
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return nil, true, nil
	}
	if err != nil {
		return func() {}, false, err
	}
	return func() {
		_ = windows.CloseHandle(h)
	}, false, nil
}

func acquireSingleInstance() (func(), bool) {
	release, alreadyRunning, err := acquireNamedMutex(appMutexName)
	if alreadyRunning {
		signalExistingInstance()
		return func() {}, true
	}
	if err != nil {
		return func() {}, false
	}
	return release, false
}

func signalExistingInstance() {
	classPtr, err := windows.UTF16PtrFromString(trayWindowClass)
	if err != nil {
		return
	}
	titlePtr, err := windows.UTF16PtrFromString(trayWindowTitle)
	if err != nil {
		return
	}

	for i := 0; i < 15; i++ {
		hwnd, _, _ := procFindWindowW.Call(
			uintptr(unsafe.Pointer(classPtr)),
			uintptr(unsafe.Pointer(titlePtr)),
		)
		if hwnd != 0 {
			var pid uint32
			procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
			if pid != 0 {
				procAllowSetForegroundWindow.Call(uintptr(pid))
			}
			procPostMessageW.Call(hwnd, wmShowApp, 0, 0)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func singleInstanceLockOption(_ *App) *options.SingleInstanceLock {
	return nil
}
