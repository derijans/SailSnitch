// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestPeerUIDReportsTheServingProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui.sock")
	listener, err := net.Listen(unixSocketNetwork, path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		if conn, err := listener.Accept(); err == nil {
			defer conn.Close()
		}
	}()

	conn, err := (&net.Dialer{}).DialContext(context.Background(), unixSocketNetwork, path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	uid, err := peerUID(conn)
	if err != nil || uid != uint32(os.Getuid()) {
		t.Fatalf("peerUID() = %d, %v; want %d", uid, err, os.Getuid())
	}
}

func TestOnlySessionUsersMayServeTheUI(t *testing.T) {
	tests := map[uint32]bool{0: false, 997: false, 99999: false, 100000: true, 100001: true, 500000: false, 600123: false}
	for uid, want := range tests {
		if got := isSessionUID(uid); got != want {
			t.Errorf("isSessionUID(%d) = %v, want %v", uid, got, want)
		}
	}
}
