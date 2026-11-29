// SPDX-License-Identifier: GPL-3.0-or-later

package peercred

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func listenForTest(t *testing.T, allowedUID uint32) (*Listener, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ui.sock")
	listener, err := Listen(path, allowedUID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener, path
}

func TestAllowedUIDIsAccepted(t *testing.T) {
	listener, path := listenForTest(t, uint32(os.Getuid()))
	accepted := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			conn.Close()
		}
		accepted <- err
	}()

	client, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if err := <-accepted; err != nil {
		t.Fatalf("Accept() error = %v, want the connection", err)
	}
}

func TestOtherUIDIsDisconnected(t *testing.T) {
	listener, path := listenForTest(t, uint32(os.Getuid())+1)
	go listener.Accept()

	client, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetReadDeadline(time.Now().Add(5 * time.Second))

	if _, err := client.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("read from rejected connection = %v, want EOF", err)
	}
}

func TestListenReplacesOnlyStaleSockets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui.sock")
	if err := os.WriteFile(path, []byte("not a socket"), 0o600); err != nil {
		t.Fatal(err)
	}

	if listener, err := Listen(path, 0); err == nil {
		listener.Close()
		t.Fatal("Listen() replaced a regular file")
	}
}
