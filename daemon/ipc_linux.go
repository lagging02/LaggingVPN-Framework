//go:build linux

package main

import (
	"net"
	"os"
	"os/user"
	"strconv"
)

const ipcEndpoint = "/run/lagging-vpnd.sock"

func listenIPC() (net.Listener, error) {
	_ = os.Remove(ipcEndpoint)
	ln, err := net.Listen("unix", ipcEndpoint)
	if err != nil {
		return nil, err
	}
	if grp, err := user.LookupGroup("laggingvpn"); err == nil {
		if gid, err := strconv.Atoi(grp.Gid); err == nil {
			_ = os.Chown(ipcEndpoint, 0, gid)
		}
	}
	_ = os.Chmod(ipcEndpoint, 0o660)
	return ln, nil
}

func dialIPC() (net.Conn, error) {
	return net.Dial("unix", ipcEndpoint)
}
