package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"laggingvpn/core"
)

func main() {
	if runIfWindowsService() {
		return
	}
	if len(os.Args) < 2 {
		fmt.Println("Usage: lagging-vpnd <serve|ctl> [args]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "serve":
		runServe()
	case "ctl":
		runCtl(os.Args[2:])
	default:
		fmt.Printf("Unknown subcommand: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func runServe() {
	ln, err := listenIPC()
	if err != nil {
		log.Fatalf("Failed to bind IPC (%s): %v", ipcEndpoint, err)
	}
	defer ln.Close()
	log.Printf("lagging-vpnd listening on %s", ipcEndpoint)

	engine := NewEngine()
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn, engine, false)
	}
}

func handleConn(conn net.Conn, engine *Engine, isService bool) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	line, err := bufio.NewReader(io.LimitReader(conn, 64*1024)).ReadBytes('\n')
	if err != nil {
		return
	}
	var req core.IPCRequest
	if err := json.Unmarshal(line, &req); err != nil {
		writeResp(conn, core.IPCResponse{OK: false, Message: err.Error()})
		return
	}

	switch req.Action {
	case "status":
		st := engine.Status()
		writeResp(conn, core.IPCResponse{OK: true, Status: &st})
	case "logs":
		writeResp(conn, core.IPCResponse{OK: true, Logs: engine.Logs()})
	case "connect":
		if req.Profile == nil || req.Settings == nil {
			writeResp(conn, core.IPCResponse{OK: false, Message: "profile and settings required"})
			return
		}
		if err := engine.Connect(*req.Profile, *req.Settings); err != nil {
			st := engine.Status()
			writeResp(conn, core.IPCResponse{OK: false, Message: err.Error(), Status: &st})
			return
		}
		st := engine.Status()
		writeResp(conn, core.IPCResponse{OK: true, Status: &st})
	case "disconnect":
		_ = engine.Disconnect()
		st := engine.Status()
		writeResp(conn, core.IPCResponse{OK: true, Status: &st})
	case "shutdown":
		_ = engine.Disconnect()
		st := engine.Status()
		if isService {
			writeResp(conn, core.IPCResponse{OK: true, Message: "Tunnel disconnected (service standby)", Status: &st})
			return
		}
		writeResp(conn, core.IPCResponse{OK: true, Message: "Daemon shutting down", Status: &st})
		go func() {
			time.Sleep(120 * time.Millisecond)
			os.Exit(0)
		}()
	default:
		writeResp(conn, core.IPCResponse{OK: false, Message: "unknown action"})
	}
}

func writeResp(conn net.Conn, resp core.IPCResponse) {
	b, _ := json.Marshal(resp)
	_, _ = conn.Write(append(b, '\n'))
}

func runCtl(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: lagging-vpnd ctl <status|up|down>")
		os.Exit(1)
	}
	sub := args[0]
	var req core.IPCRequest
	switch sub {
	case "status":
		req.Action = "status"
	case "down":
		req.Action = "disconnect"
	case "stop":
		req.Action = "shutdown"
	case "up":
		fs := flag.NewFlagSet("up", flag.ExitOnError)
		profileID := fs.String("profile", "loc-sg-1", "Location ID")
		mode := fs.String("mode", string(core.ModeRobloxSplit), "Tunnel mode")
		_ = fs.Parse(args[1:])
		var chosen *core.ServerProfile
		for _, p := range core.DefaultProfiles() {
			if p.ID == *profileID {
				cp := p
				chosen = &cp
				break
			}
		}
		if chosen == nil {
			fmt.Printf("Unknown profile: %s\n", *profileID)
			os.Exit(1)
		}
		settings := core.DefaultSettings()
		settings.ActiveProfileID = *profileID
		settings.ActiveMode = core.TunnelMode(*mode)
		req = core.IPCRequest{Action: "connect", Profile: chosen, Settings: &settings}
	default:
		fmt.Printf("Unknown ctl command: %s\n", sub)
		os.Exit(1)
	}

	conn, err := dialIPC()
	if err != nil {
		fmt.Printf("Daemon unreachable (%s): %v\n", ipcEndpoint, err)
		os.Exit(1)
	}
	defer conn.Close()
	b, _ := json.Marshal(req)
	_, _ = conn.Write(append(b, '\n'))
	respBytes, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		fmt.Printf("Read failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(respBytes))
}
