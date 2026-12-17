package web

import (
	"net"
	"strings"
	"testing"
)

// Starting on a busy port must tell the user how to recover instead of only
// restating the kernel error; this is the most common first-run failure.
func TestNewServerExplainsPortConflict(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot reserve a port: %v", err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port

	_, err = NewServer(ServerOptions{Host: "127.0.0.1", Port: port})
	if err == nil {
		t.Fatal("NewServer must fail on an occupied port")
	}
	message := err.Error()
	if !strings.Contains(message, "address already in use") {
		t.Fatalf("message must keep the underlying cause, got %q", message)
	}
	if !strings.Contains(message, "--port") {
		t.Fatalf("message must suggest how to recover, got %q", message)
	}
}
