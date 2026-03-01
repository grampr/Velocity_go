package bench

import (
	"context"
	"io"
	"net"
)

func StartEchoServer(ctx context.Context, bind string) (string, error) {
	ln, err := net.Listen("tcp", bind)
	if err != nil {
		return "", err
	}

	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					return
				}
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}(conn)
		}
	}()

	return ln.Addr().String(), nil
}
