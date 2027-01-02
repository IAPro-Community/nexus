package sandbox

import (
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

// The bridge is a pair: inside the sandbox, the loopback_bridge helper binds
// the forwarded TCP ports and dials a Unix socket; on the host, the launcher
// starts this forwarder, which accepts the sandbox-side connection (the Unix
// socket path is bound-mounted into the namespace) and relays it to the host
// loopback service on the same port.

// HostBridge is the host side of a loopback forward. It accepts SOCKS5
// CONNECT requests from the sandbox bridge and dials only the loopback ports
// the launch explicitly forwarded.
type HostBridge struct {
	SocketPath string
	Allowed    map[string]bool
	Ports      []int
	closeOnce  sync.Once
	listener   net.Listener
}

// StartHostBridge opens the launcher-owned control socket inside dir.
func StartHostBridge(dir string, ports []int) (*HostBridge, error) {
	if len(ports) == 0 {
		return nil, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	control, err := os.CreateTemp(dir, "bridge-")
	if err != nil {
		return nil, err
	}
	socketPath := control.Name()
	_ = control.Close()
	_ = os.Remove(socketPath)
	bridge := &HostBridge{SocketPath: socketPath, Allowed: map[string]bool{}}
	for _, port := range ports {
		bridge.Ports = append(bridge.Ports, port)
		bridge.Allowed["127.0.0.1:"+fmt.Sprint(port)] = true
	}
	_ = os.Remove(bridge.SocketPath)
	listener, err := net.Listen("unix", bridge.SocketPath)
	if err != nil {
		return nil, fmt.Errorf("bind sandbox host bridge: %w", err)
	}
	bridge.listener = listener
	go bridge.acceptLoop()
	return bridge, nil
}

func (b *HostBridge) acceptLoop() {
	for {
		conn, err := b.listener.Accept()
		if err != nil {
			return
		}
		go b.serveConnection(conn)
	}
}

// serveConnection performs the SOCKS5 greeting/handshake and the CONNECT.
func (b *HostBridge) serveConnection(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	head := make([]byte, 2)
	if _, err := io.ReadFull(conn, head); err != nil || head[0] != 0x05 {
		return
	}
	methods := make([]byte, int(head[1]))
	if _, err := io.ReadFull(conn, methods); err != nil {
		return
	}
	if _, err := conn.Write([]byte{0x05, 0x00}); err != nil {
		return
	}
	request := make([]byte, 4)
	if _, err := io.ReadFull(conn, request); err != nil || request[0] != 0x05 || request[1] != 0x01 {
		return
	}
	host := ""
	switch request[3] {
	case 0x01:
		addr := make([]byte, 4)
		if _, err := io.ReadFull(conn, addr); err != nil {
			return
		}
		host = net.IP(addr).String()
	case 0x03:
		length := make([]byte, 1)
		if _, err := io.ReadFull(conn, length); err != nil {
			return
		}
		name := make([]byte, int(length[0]))
		if _, err := io.ReadFull(conn, name); err != nil {
			return
		}
		host = string(name)
	default:
		return
	}
	portBytes := make([]byte, 2)
	if _, err := io.ReadFull(conn, portBytes); err != nil {
		return
	}
	target := net.JoinHostPort(host, fmt.Sprint(int(portBytes[0])<<8|int(portBytes[1])))
	normalized := target
	if host == "localhost" || host == "::1" {
		normalized = "127.0.0.1:" + fmt.Sprint(int(portBytes[0])<<8|int(portBytes[1]))
	}
	if !b.Allowed[normalized] {
		_, _ = conn.Write([]byte{0x05, 0x02, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	upstream, err := net.DialTimeout("tcp", target, 5*time.Second)
	if err != nil {
		_, _ = conn.Write([]byte{0x05, 0x05, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstream.Close()
	_ = conn.SetDeadline(time.Time{})
	if _, err := conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0}); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(upstream, conn)
		done <- struct{}{}
	}()
	_, _ = io.Copy(conn, upstream)
	<-done
}

// Close tears down the control socket.
func (b *HostBridge) Close() {
	if b == nil {
		return
	}
	b.closeOnce.Do(func() {
		if b.listener != nil {
			_ = b.listener.Close()
		}
		_ = os.Remove(b.SocketPath)
	})
}
