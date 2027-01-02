package sandbox

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// runFilterProxy answers every CONNECT beyond the explicit loopback allowlist
// with an observable 403. It binds inside the private network namespace, so
// external destinations have no route at all; the proxy exists for tools that
// only respect HTTP(S)_PROXY.
//
// flags: --allow <csv ports> --listen 127.0.0.1:<port>
func runFilterProxy(args []string) int {
	allow := map[string]struct{}{}
	listen := "127.0.0.1:0"
	for i := 0; i+1 < len(args); i += 2 {
		switch args[i] {
		case "--allow":
			for _, field := range strings.Split(args[i+1], ",") {
				field = strings.TrimSpace(field)
				if field == "" {
					continue
				}
				for _, host := range []string{"127.0.0.1", "localhost", "[::1]", "::1"} {
					allow[strings.ToLower(host+":"+field)] = struct{}{}
				}
			}
		case "--listen":
			listen = args[i+1]
		}
	}
	listener, err := net.Listen("tcp", listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sandbox filter proxy:", err)
		return 1
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go proxyConnection(conn, allow)
	}
}

func proxyConnection(conn net.Conn, allow map[string]struct{}) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(60 * time.Second))
	reader := bufio.NewReader(conn)
	first, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	fields := strings.Fields(first)
	if len(fields) < 2 || !strings.EqualFold(fields[0], "CONNECT") {
		_, _ = io.WriteString(conn, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return
	}
	target := strings.ToLower(fields[1])
	if _, ok := allow[target]; !ok {
		_, _ = io.WriteString(conn, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil || line == "\r\n" || line == "\n" {
			break
		}
	}
	upstream, err := net.DialTimeout("tcp", fields[1], 5*time.Second)
	if err != nil {
		_, _ = io.WriteString(conn, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return
	}
	defer upstream.Close()
	_ = conn.SetDeadline(time.Time{})
	_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
	var once sync.Once
	closeBoth := func() {
		once.Do(func() {
			_ = conn.Close()
			_ = upstream.Close()
		})
	}
	go func() {
		_, _ = io.Copy(upstream, reader)
		closeBoth()
	}()
	_, _ = io.Copy(conn, upstream)
	closeBoth()
}

// runLoopbackBridge relays forwarded host loopback ports into the private
// namespace. For every accepted connection it opens a SOCKS5 CONNECT to the
// host-side bridge control socket (bound-mounted into the namespace); the host
// bridge only dials the ports this launch explicitly forwarded.
//
// flags: --ports <csv> --socket <sandbox-visible socket path>
func runLoopbackBridge(args []string) int {
	var ports []string
	socketPath := ""
	for i := 0; i+1 < len(args); i += 2 {
		switch args[i] {
		case "--ports":
			for _, field := range strings.Split(args[i+1], ",") {
				if field = strings.TrimSpace(field); field != "" {
					ports = append(ports, field)
				}
			}
		case "--socket":
			socketPath = args[i+1]
		}
	}
	if len(ports) == 0 || socketPath == "" {
		fmt.Fprintln(os.Stderr, "sandbox loopback bridge: ports and socket are required")
		return 1
	}
	for _, port := range ports {
		listener, err := net.Listen("tcp", "127.0.0.1:"+port)
		if err != nil {
			fmt.Fprintln(os.Stderr, "sandbox loopback bridge listen:", err)
			continue
		}
		go func(listener net.Listener, port string) {
			for {
				conn, err := listener.Accept()
				if err != nil {
					continue
				}
				go bridgeConnection(conn, socketPath, port)
			}
		}(listener, port)
	}
	select {}
}

func bridgeConnection(conn net.Conn, socketPath, port string) {
	defer conn.Close()
	upstream, err := net.DialTimeout("unix", socketPath, 5*time.Second)
	if err != nil {
		return
	}
	defer upstream.Close()
	_ = upstream.SetDeadline(time.Now().Add(10 * time.Second))
	// SOCKS5 greeting: no authentication.
	if _, err := upstream.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		return
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(upstream, reply); err != nil || reply[0] != 0x05 || reply[1] != 0x00 {
		return
	}
	portNumber, convErr := strconv.Atoi(port)
	if convErr != nil {
		return
	}
	request := []byte{0x05, 0x01, 0x00, 0x01, 127, 0, 0, 1, byte(portNumber >> 8), byte(portNumber)}
	if _, err := upstream.Write(request); err != nil {
		return
	}
	connect := make([]byte, 10)
	if _, err := io.ReadFull(upstream, connect); err != nil || connect[1] != 0x00 {
		return
	}
	_ = upstream.SetDeadline(time.Time{})
	var once sync.Once
	closeBoth := func() {
		once.Do(func() {
			_ = conn.Close()
			_ = upstream.Close()
		})
	}
	go func() {
		_, _ = io.Copy(upstream, conn)
		closeBoth()
	}()
	_, _ = io.Copy(conn, upstream)
	closeBoth()
}
