package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"laggingvpn/core"
)

type Engine struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	cmdDone chan struct{}
	status  core.TunnelStatus
	logs    []string
}

func NewEngine() *Engine {
	return &Engine{
		status: core.TunnelStatus{
			State: core.StateDisconnected,
			Mode:  core.ModeFullTunnel,
		},
	}
}

func randomHexSecret(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (e *Engine) appendLog(line string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ts := time.Now().Format("15:04:05")
	e.logs = append(e.logs, fmt.Sprintf("[%s] %s", ts, line))
	if len(e.logs) > 120 {
		e.logs = e.logs[len(e.logs)-120:]
	}
}

func (e *Engine) Status() core.TunnelStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.status
}

func (e *Engine) Logs() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]string, len(e.logs))
	copy(out, e.logs)
	return out
}

func (e *Engine) Connect(profile core.ServerProfile, settings core.AppSettings) error {
	if err := e.Disconnect(); err != nil {
		return err
	}

	isLinux := runtime.GOOS == "linux"
	clashSecret := randomHexSecret(32)
	cfgBytes, err := core.BuildSingBoxConfigWithSecret(profile, settings, isLinux, clashSecret)
	if err != nil {
		e.setError(err.Error())
		return err
	}

	binName := "sing-box"
	if runtime.GOOS == "windows" {
		binName = "sing-box.exe"
	}
	// Security: Never search untrusted PATH via exec.LookPath when running elevated.
	exePath, err := os.Executable()
	if err != nil {
		e.setError(err.Error())
		return err
	}
	binPath := filepath.Join(filepath.Dir(exePath), binName)
	if _, statErr := os.Stat(binPath); statErr != nil {
		msg := fmt.Sprintf("%s not found in daemon directory (%s)", binName, filepath.Dir(exePath))
		e.setError(msg)
		return fmt.Errorf("%s", msg)
	}

	e.mu.Lock()
	e.status.State = core.StateConnecting
	e.status.ProfileID = profile.ID
	e.status.ProfileName = profile.Name
	e.status.Mode = settings.ActiveMode
	e.status.LastError = ""
	e.mu.Unlock()

	// Pipe config directly via stdin so private keys / secrets never touch disk.
	cmd := exec.Command(binPath, "run", "-c", "stdin")
	configureChildProcess(cmd)
	cmd.Stdin = bytes.NewReader(cfgBytes)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		e.setError(err.Error())
		return err
	}

	done := make(chan struct{})
	e.mu.Lock()
	e.cmd = cmd
	e.cmdDone = done
	now := time.Now()
	e.status.State = core.StateConnected
	e.status.ConnectedAt = &now
	e.mu.Unlock()

	e.appendLog(fmt.Sprintf("Connected profile=%s mode=%s", profile.Name, settings.ActiveMode))
	go e.streamPipe(stdout)
	go e.streamPipe(stderr)
	go e.refreshExitGeoIP(profile, settings.ActiveMode)
	go e.pollTrafficStats(cmd, clashSecret)
	go func() {
		waitErr := cmd.Wait()
		close(done)
		e.mu.Lock()
		if e.cmd == cmd {
			e.cmd = nil
			e.cmdDone = nil
			e.status.State = core.StateDisconnected
			e.status.ConnectedAt = nil
			if waitErr != nil {
				e.status.LastError = waitErr.Error()
			}
		}
		e.mu.Unlock()
		e.appendLog("Tunnel process exited")
	}()
	return nil
}

func (e *Engine) Disconnect() error {
	e.mu.Lock()
	cmd := e.cmd
	done := e.cmdDone
	e.cmd = nil
	e.cmdDone = nil
	e.status.State = core.StateDisconnected
	e.status.ConnectedAt = nil
	e.status.ExitIP = ""
	e.status.ExitCountry = ""
	e.status.RxBytesPerSec = 0
	e.status.TxBytesPerSec = 0
	e.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		gracefulStopProcess(cmd, done)
		e.appendLog("Tunnel disconnected")
	}
	return nil
}

func (e *Engine) setError(msg string) {
	e.mu.Lock()
	e.status.State = core.StateError
	e.status.LastError = msg
	e.mu.Unlock()
	e.appendLog("ERROR: " + msg)
}

func (e *Engine) streamPipe(r io.Reader) {
	if r == nil {
		return
	}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		e.appendLog(sc.Text())
	}
}

func (e *Engine) refreshExitGeoIP(profile core.ServerProfile, mode core.TunnelMode) {
	time.Sleep(1500 * time.Millisecond)
	if mode == core.ModeRobloxSplit {
		var latency int64
		if profile.Protocol != core.ProtoWireGuard && profile.ServerAddress != "" && profile.ServerPort > 0 {
			t0 := time.Now()
			if conn, err := net.DialTimeout("tcp", net.JoinHostPort(profile.ServerAddress, strconv.Itoa(profile.ServerPort)), 3*time.Second); err == nil {
				_ = conn.Close()
				latency = time.Since(t0).Milliseconds()
			}
		}
		e.mu.Lock()
		if e.status.State == core.StateConnected {
			e.status.ExitIP = "Split Route"
			e.status.ExitCountry = profile.CountryCode
			e.status.LatencyMs = latency
		}
		e.mu.Unlock()
		return
	}

	client := &http.Client{Timeout: 6 * time.Second}
	t0 := time.Now()
	resp, err := client.Get("https://ipwho.is/")
	if err != nil {
		return
	}
	defer resp.Body.Close()
	latency := time.Since(t0).Milliseconds()
	var parsed struct {
		Success     bool   `json:"success"`
		CountryCode string `json:"country_code"`
		IP          string `json:"ip"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err == nil && parsed.Success {
		e.mu.Lock()
		if e.status.State == core.StateConnected {
			e.status.ExitIP = parsed.IP
			e.status.ExitCountry = parsed.CountryCode
			e.status.LatencyMs = latency
		}
		e.mu.Unlock()
	}
}

func (e *Engine) pollTrafficStats(ownerCmd *exec.Cmd, clashSecret string) {
	time.Sleep(1200 * time.Millisecond)
	client := &http.Client{Timeout: 0}
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:19090/traffic", nil)
	if err != nil {
		return
	}
	if clashSecret != "" {
		req.Header.Set("Authorization", "Bearer "+clashSecret)
	}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		e.mu.Lock()
		stillOwner := e.cmd == ownerCmd && e.status.State == core.StateConnected
		e.mu.Unlock()
		if !stillOwner {
			return
		}
		var tick struct {
			Up   uint64 `json:"up"`
			Down uint64 `json:"down"`
		}
		if json.Unmarshal(sc.Bytes(), &tick) == nil {
			e.mu.Lock()
			if e.cmd == ownerCmd {
				e.status.TxBytesPerSec = tick.Up
				e.status.RxBytesPerSec = tick.Down
				e.status.TotalTxBytes += tick.Up
				e.status.TotalRxBytes += tick.Down
			}
			e.mu.Unlock()
		}
	}
}
