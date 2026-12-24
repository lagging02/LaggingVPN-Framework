//go:build windows

package main

import (
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func configureChildProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
		HideWindow:    true,
	}
}

func gracefulStopProcess(cmd *exec.Cmd, done <-chan struct{}) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	// Under Windows Service (Session 0 without console), GenerateConsoleCtrlEvent
	// returns ERROR_INVALID_HANDLE; terminate immediately instead of stalling 2.5s.
	if err := windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(cmd.Process.Pid)); err != nil {
		_ = cmd.Process.Kill()
		return
	}
	select {
	case <-done:
		return
	case <-time.After(2500 * time.Millisecond):
		_ = cmd.Process.Kill()
	}
}
