// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"fmt"
	"net"

	"golang.org/x/sys/unix"
)

const (
	firstSessionUID      = 100000
	firstAndroidUID      = 500000
	unixSocketNetwork    = "unix"
)

func dialSessionAgent(ctx context.Context, network, address string) (net.Conn, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}
	if network != unixSocketNetwork {
		return conn, nil
	}
	uid, err := peerUID(conn)
	if err == nil && !isSessionUID(uid) {
		err = fmt.Errorf("UI socket %s is served by uid %d, not by a session user", address, uid)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func isSessionUID(uid uint32) bool {
	return uid >= firstSessionUID && uid < firstAndroidUID
}

func peerUID(conn net.Conn) (uint32, error) {
	unixConn, isUnix := conn.(*net.UnixConn)
	if !isUnix {
		return 0, fmt.Errorf("not a unix socket connection")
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
