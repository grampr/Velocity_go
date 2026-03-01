//go:build !linux

package core

import (
	"io"
	"net"
)

func relayOneWay(dst net.Conn, src net.Conn) error {
	_, err := io.Copy(dst, src)
	return err
}
