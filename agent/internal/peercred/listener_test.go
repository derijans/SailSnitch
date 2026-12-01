// SPDX-License-Identifier: GPL-3.0-or-later

package peercred

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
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

func supplementaryGroup(t *testing.T) int {
	t.Helper()
	groups, err := os.Getgroups()
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range groups {
		if group != os.Getgid() {
			return group
		}
	}
	t.Skip("the test user has no supplementary group")
	return 0
}

func TestSocketTakesTheGroupOfItsDirectory(t *testing.T) {
	socketGroup := supplementaryGroup(t)
	directory := t.TempDir()
	if err := os.Chown(directory, -1, socketGroup); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "ui.sock")

	listener, err := Listen(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := int(info.Sys().(*syscall.Stat_t).Gid); got != socketGroup {
		t.Fatalf("socket group = %d, want the directory group %d", got, socketGroup)
	}
	if got := info.Mode().Perm(); got != socketMode {
		t.Fatalf("socket mode = %v, want %v", got, socketMode)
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
