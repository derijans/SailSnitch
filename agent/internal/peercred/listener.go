// SPDX-License-Identifier: GPL-3.0-or-later

// Package peercred provides a unix socket listener that accepts connections
// from one uid only, checked with SO_PEERCRED.
package peercred

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

const socketMode fs.FileMode = 0o660

const keepOwner = -1

// Listener accepts only connections whose peer runs as AllowedUID.
type Listener struct {
	net.Listener
	AllowedUID uint32
}

// Listen creates the unix socket at path, replacing a stale socket file.
func Listen(path string, allowedUID uint32) (*Listener, error) {
	if err := removeStaleSocket(path); err != nil {
		return nil, err
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := shareWithDirectoryGroup(path); err != nil {
		listener.Close()
		return nil, err
	}
	return &Listener{Listener: listener, AllowedUID: allowedUID}, nil
}

func shareWithDirectoryGroup(path string) error {
	directory, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return err
	}
	directoryOwner, isUnixStat := directory.Sys().(*syscall.Stat_t)
	if !isUnixStat {
		return fmt.Errorf("no owner information for the directory of %s", path)
	}
	if err := os.Lchown(path, keepOwner, int(directoryOwner.Gid)); err != nil {
		return err
	}
	return os.Chmod(path, socketMode)
}

func removeStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSocket == 0 {
		return fmt.Errorf("%s exists and is not a socket", path)
	}
	return os.Remove(path)
}

// Accept waits for the next connection from the allowed uid. Connections
// from other uids are closed without being returned.
func (l *Listener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		uid, err := PeerUID(conn)
		if err == nil && uid == l.AllowedUID {
			return conn, nil
		}
		slog.Warn("rejected UI socket client", "uid", uid, "error", err)
		conn.Close()
	}
}

// PeerUID returns the uid of the process at the other end of a unix socket.
func PeerUID(conn net.Conn) (uint32, error) {
	unixConn, isUnix := conn.(*net.UnixConn)
	if !isUnix {
		return 0, errors.New("not a unix socket connection")
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var credentials *unix.Ucred
	var credentialsErr error
	if err := raw.Control(func(fd uintptr) {
		credentials, credentialsErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return 0, err
	}
	if credentialsErr != nil {
		return 0, credentialsErr
	}
	return credentials.Uid, nil
}
