//go:build linux

package core

import (
	"io"
	"net"
)

// relayOneWay prefers kernel-assisted transfer on Linux.
// net.TCPConn.ReadFrom uses the optimized socket path where available.
func relayOneWay(dst net.Conn, src net.Conn) error {
	if tcpDst, ok := dst.(*net.TCPConn); ok {
		if _, err := tcpDst.ReadFrom(src); err == nil {
			return nil
		}
	}
	_, err := io.Copy(dst, src)
	return err
}
