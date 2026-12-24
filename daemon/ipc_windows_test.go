//go:build windows

package main

import "testing"

func TestIsAllowedIPCClientPath(t *testing.T) {
	daemonPath := `C:\Program Files\LaggingVPN\lagging-vpnd.exe`

	cases := []struct {
		name       string
		clientPath string
		want       bool
	}{
		{
			name:       "ui client in same install dir",
			clientPath: `C:\Program Files\LaggingVPN\LaggingVPN.exe`,
			want:       true,
		},
		{
			name:       "case insensitive ui client",
			clientPath: `c:\program files\laggingvpn\laggingvpn.exe`,
			want:       true,
		},
		{
			name:       "cli ctl in same install dir",
			clientPath: `C:\Program Files\LaggingVPN\lagging-vpnd.exe`,
			want:       true,
		},
		{
			name:       "different directory",
			clientPath: `C:\Users\victim\Downloads\LaggingVPN.exe`,
			want:       false,
		},
		{
			name:       "untrusted binary in same dir",
			clientPath: `C:\Program Files\LaggingVPN\powershell.exe`,
			want:       false,
		},
		{
			name:       "path traversal outside install dir",
			clientPath: `C:\Program Files\LaggingVPN\..\Other\LaggingVPN.exe`,
			want:       false,
		},
		{
			name:       "empty client path",
			clientPath: "",
			want:       false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAllowedIPCClientPath(daemonPath, tc.clientPath); got != tc.want {
				t.Errorf("isAllowedIPCClientPath(%q, %q) = %v, want %v", daemonPath, tc.clientPath, got, tc.want)
			}
		})
	}
}
