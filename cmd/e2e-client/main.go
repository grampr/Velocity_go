package main

import (
	"fmt"
	"io"
	"net"
	"time"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

func main() {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:25577", 3*time.Second)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	hs := mcproto.BuildHandshakePacket(769, "localhost", 25577, mcproto.NextStateLogin)
	ls := mcproto.BuildLoginStartPacket("e2e-user")
	if _, err := conn.Write(hs); err != nil {
		panic(err)
	}
	if _, err := conn.Write(ls); err != nil {
		panic(err)
	}

	drain := make([]byte, len(hs)+len(ls))
	if _, err := io.ReadFull(conn, drain); err != nil {
		panic(err)
	}

	payload := []byte("E2E_PROXY_OK")
	if _, err := conn.Write(payload); err != nil {
		panic(err)
	}
	out := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, out); err != nil {
		panic(err)
	}

	if string(out) != string(payload) {
		panic(fmt.Sprintf("unexpected echo: %q", string(out)))
	}
	fmt.Println("E2E_OK", string(out))
}
