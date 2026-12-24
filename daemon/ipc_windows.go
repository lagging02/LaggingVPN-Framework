//go:build windows

package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ipcEndpoint = `\\.\pipe\lagging-vpnd`
	// Protected DACL: SYSTEM (Full), Administrators (Full), Interactive Users (Read/Write).
	pipeSDDL = "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;IU)"
)

var (
	kernel32                      = windows.NewLazySystemDLL("kernel32.dll")
	procGetNamedPipeClientProcessId = kernel32.NewProc("GetNamedPipeClientProcessId")
)

type pipeAddr string

func (a pipeAddr) Network() string { return "pipe" }
func (a pipeAddr) String() string  { return string(a) }

type pipeConn struct {
	file *os.File
}

func (c *pipeConn) Read(b []byte) (int, error)         { return c.file.Read(b) }
func (c *pipeConn) Write(b []byte) (int, error)        { return c.file.Write(b) }
func (c *pipeConn) Close() error                       { return c.file.Close() }
func (c *pipeConn) LocalAddr() net.Addr                { return pipeAddr(ipcEndpoint) }
func (c *pipeConn) RemoteAddr() net.Addr               { return pipeAddr(ipcEndpoint) }
func (c *pipeConn) SetDeadline(t time.Time) error      { return c.file.SetDeadline(t) }
func (c *pipeConn) SetReadDeadline(t time.Time) error  { return c.file.SetReadDeadline(t) }
func (c *pipeConn) SetWriteDeadline(t time.Time) error { return c.file.SetWriteDeadline(t) }

type namedPipeListener struct {
	mu            sync.Mutex
	closed        bool
	sa            *windows.SecurityAttributes
	pipeName      *uint16
	pendingHandle windows.Handle
}

func listenIPC() (net.Listener, error) {
	sd, err := windows.SecurityDescriptorFromString(pipeSDDL)
	if err != nil {
		return nil, fmt.Errorf("build pipe SDDL: %w", err)
	}
	sa := &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
		InheritHandle:      0,
	}
	pipeName, err := windows.UTF16PtrFromString(ipcEndpoint)
	if err != nil {
		return nil, err
	}
	// Keep the first exclusive pipe handle open and hand it directly to the first Accept()
	// to eliminate any race window between bind and accept.
	h, err := createPipeInstance(pipeName, sa, true)
	if err != nil {
		return nil, fmt.Errorf("create exclusive named pipe %s: %w", ipcEndpoint, err)
	}

	return &namedPipeListener{
		sa:            sa,
		pipeName:      pipeName,
		pendingHandle: h,
	}, nil
}

func createPipeInstance(pipeName *uint16, sa *windows.SecurityAttributes, first bool) (windows.Handle, error) {
	openMode := uint32(windows.PIPE_ACCESS_DUPLEX)
	if first {
		openMode |= windows.FILE_FLAG_FIRST_PIPE_INSTANCE
	}
	pipeMode := uint32(windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | windows.PIPE_REJECT_REMOTE_CLIENTS)
	return windows.CreateNamedPipe(
		pipeName,
		openMode,
		pipeMode,
		windows.PIPE_UNLIMITED_INSTANCES,
		65536,
		65536,
		0,
		sa,
	)
}

func (l *namedPipeListener) Accept() (net.Conn, error) {
	for {
		l.mu.Lock()
		if l.closed {
			l.mu.Unlock()
			return nil, net.ErrClosed
		}
		h := l.pendingHandle
		l.pendingHandle = 0
		l.mu.Unlock()

		var err error
		if h == 0 {
			h, err = createPipeInstance(l.pipeName, l.sa, false)
			if err != nil {
				return nil, err
			}
		}
		err = windows.ConnectNamedPipe(h, nil)
		if err != nil && err != windows.ERROR_PIPE_CONNECTED {
			_ = windows.CloseHandle(h)
			return nil, err
		}
		if err := verifyPipeClientProcess(h); err != nil {
			log.Printf("IPC rejected unauthorized client: %v", err)
			_ = windows.DisconnectNamedPipe(h)
			_ = windows.CloseHandle(h)
			continue
		}
		return &pipeConn{file: os.NewFile(uintptr(h), ipcEndpoint)}, nil
	}
}

func isAllowedIPCClientPath(daemonExePath, clientExePath string) bool {
	if strings.TrimSpace(daemonExePath) == "" || strings.TrimSpace(clientExePath) == "" {
		return false
	}
	daemonClean := filepath.Clean(daemonExePath)
	clientClean := filepath.Clean(clientExePath)
	if !strings.EqualFold(filepath.Dir(clientClean), filepath.Dir(daemonClean)) {
		return false
	}
	base := strings.ToLower(filepath.Base(clientClean))
	return base == "laggingvpn.exe" || base == "lagging-vpnd.exe"
}

func verifyPipeClientProcess(h windows.Handle) error {
	var clientPID uint32
	r, _, callErr := procGetNamedPipeClientProcessId.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&clientPID)),
	)
	if r == 0 || clientPID == 0 {
		return fmt.Errorf("GetNamedPipeClientProcessId failed: %w", callErr)
	}
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, clientPID)
	if err != nil {
		return fmt.Errorf("OpenProcess(%d): %w", clientPID, err)
	}
	defer windows.CloseHandle(proc)

	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(proc, 0, &buf[0], &size); err != nil {
		return fmt.Errorf("QueryFullProcessImageName(%d): %w", clientPID, err)
	}
	clientExe := windows.UTF16ToString(buf[:size])
	if resolved, err := filepath.EvalSymlinks(clientExe); err == nil && resolved != "" {
		clientExe = resolved
	}

	daemonExe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("os.Executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(daemonExe); err == nil && resolved != "" {
		daemonExe = resolved
	}

	if !isAllowedIPCClientPath(daemonExe, clientExe) {
		return fmt.Errorf("untrusted client image %q (pid=%d)", clientExe, clientPID)
	}
	return nil
}

func (l *namedPipeListener) Close() error {
	l.mu.Lock()
	l.closed = true
	h := l.pendingHandle
	l.pendingHandle = 0
	l.mu.Unlock()
	if h != 0 {
		_ = windows.CloseHandle(h)
	}
	return nil
}

func (l *namedPipeListener) Addr() net.Addr {
	return pipeAddr(ipcEndpoint)
}

func dialIPC() (net.Conn, error) {
	pipeName, err := windows.UTF16PtrFromString(ipcEndpoint)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(
		pipeName,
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
	if err := verifyPipeOwnedByAdmin(h); err != nil {
		_ = windows.CloseHandle(h)
		return nil, err
	}
	return &pipeConn{file: os.NewFile(uintptr(h), ipcEndpoint)}, nil
}

func verifyPipeOwnedByAdmin(h windows.Handle) error {
	sd, err := windows.GetSecurityInfo(
		h,
		windows.SE_KERNEL_OBJECT,
		windows.OWNER_SECURITY_INFORMATION,
	)
	if err != nil {
		return fmt.Errorf("verify pipe owner: %w", err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return fmt.Errorf("pipe owner missing")
	}
	if owner.IsWellKnown(windows.WinLocalSystemSid) || owner.IsWellKnown(windows.WinBuiltinAdministratorsSid) {
		return nil
	}
	return fmt.Errorf("refusing untrusted IPC pipe owner: %s", owner.String())
}
