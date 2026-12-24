//go:build linux

package main

import (
	"fmt"
	"net"
	"time"
)

func dialDaemonIPC() (net.Conn, error) {
	return net.DialTimeout("unix", "/run/lagging-vpnd.sock", 400*time.Millisecond)
}

func ensureDaemonRunning() error {
	if conn, err := dialDaemonIPC(); err == nil {
		conn.Close()
		return nil
	}
	return fmt.Errorf("background tunnel service offline — run install-linux-service.sh or systemctl start lagging-vpnd")
}
