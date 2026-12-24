//go:build windows

package main

import (
	"log"

	"golang.org/x/sys/windows/svc"
)

const windowsServiceName = "LaggingVPND"

type laggingService struct {
	engine *Engine
}

func (m *laggingService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
	changes <- svc.Status{State: svc.StartPending}

	ln, err := listenIPC()
	if err != nil {
		log.Printf("Service failed to bind IPC (%s): %v", ipcEndpoint, err)
		return false, 1
	}
	defer ln.Close()

	m.engine = NewEngine()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go handleConn(conn, m.engine, true)
		}
	}()

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			changes <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending}
			_ = m.engine.Disconnect()
			_ = ln.Close()
			return false, 0
		}
	}
	return false, 0
}

func runIfWindowsService() bool {
	isSvc, err := svc.IsWindowsService()
	if err != nil || !isSvc {
		return false
	}
	if err := svc.Run(windowsServiceName, &laggingService{}); err != nil {
		log.Printf("Windows service %s exited with error: %v", windowsServiceName, err)
	}
	return true
}
