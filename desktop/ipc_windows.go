//go:build windows

package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const daemonPipeName = `\\.\pipe\lagging-vpnd`

type clientPipeAddr string

func (a clientPipeAddr) Network() string { return "pipe" }
func (a clientPipeAddr) String() string  { return string(a) }

type clientPipeConn struct {
	file *os.File
}

func (c *clientPipeConn) Read(b []byte) (int, error)         { return c.file.Read(b) }
func (c *clientPipeConn) Write(b []byte) (int, error)        { return c.file.Write(b) }
func (c *clientPipeConn) Close() error                       { return c.file.Close() }
func (c *clientPipeConn) LocalAddr() net.Addr                { return clientPipeAddr(daemonPipeName) }
func (c *clientPipeConn) RemoteAddr() net.Addr               { return clientPipeAddr(daemonPipeName) }
func (c *clientPipeConn) SetDeadline(t time.Time) error      { return c.file.SetDeadline(t) }
func (c *clientPipeConn) SetReadDeadline(t time.Time) error  { return c.file.SetReadDeadline(t) }
func (c *clientPipeConn) SetWriteDeadline(t time.Time) error { return c.file.SetWriteDeadline(t) }

func dialDaemonIPC() (net.Conn, error) {
	pipePtr, err := windows.UTF16PtrFromString(daemonPipeName)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(
		pipePtr,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		0,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	if err != nil {
		return nil, err
	}
	// Anti-squatting: verify pipe is owned by SYSTEM or Administrators before sending credentials.
	if err := verifyDaemonPipeOwner(h); err != nil {
		_ = windows.CloseHandle(h)
		return nil, err
	}
	return &clientPipeConn{file: os.NewFile(uintptr(h), daemonPipeName)}, nil
}

func verifyDaemonPipeOwner(h windows.Handle) error {
	sd, err := windows.GetSecurityInfo(
		h,
		windows.SE_KERNEL_OBJECT,
		windows.OWNER_SECURITY_INFORMATION,
	)
	if err != nil {
		return fmt.Errorf("verify daemon pipe owner: %w", err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return fmt.Errorf("daemon pipe owner missing")
	}
	if owner.IsWellKnown(windows.WinLocalSystemSid) || owner.IsWellKnown(windows.WinBuiltinAdministratorsSid) {
		return nil
	}
	return fmt.Errorf("untrusted IPC pipe owner (%s)", owner.String())
}

// ensureDaemonRunning checks if the LaggingVPND Windows Service or helper is listening.
// If installed as a Windows Service, dialDaemonIPC succeeds immediately with zero UAC prompts.
// Otherwise (portable mode), it elevates lagging-vpnd.exe silently via System32 shell32.dll.
func ensureDaemonRunning() error {
	if conn, err := dialDaemonIPC(); err == nil {
		conn.Close()
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot locate app directory: %w", err)
	}
	dir := filepath.Dir(exe)
	daemonPath := filepath.Join(dir, "lagging-vpnd.exe")
	if _, err := os.Stat(daemonPath); err != nil {
		return fmt.Errorf("missing background helper %s", daemonPath)
	}

	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(daemonPath)
	params, _ := windows.UTF16PtrFromString("serve")
	workdir, _ := windows.UTF16PtrFromString(dir)

	shell32Sys := windows.NewLazySystemDLL("shell32.dll")
	shellExecute := shell32Sys.NewProc("ShellExecuteW")
	ret, _, callErr := shellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)),
		uintptr(unsafe.Pointer(workdir)),
		0, // SW_HIDE
	)
	if ret <= 32 {
		return fmt.Errorf("administrator permission required to start tunnel (%v)", callErr)
	}

	deadline := time.Now().Add(7 * time.Second)
	for time.Now().Before(deadline) {
		if conn, err := dialDaemonIPC(); err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("background tunnel helper did not respond in time")
}
