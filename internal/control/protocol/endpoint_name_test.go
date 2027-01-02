package protocol

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEndpointNeverLeavesTheSocketFolder(t *testing.T) {
	for _, id := range []string{"", "..", "../../etc/passwd", "/tmp/x", `..\x`, "a\x00b"} {
		if _, err := Listen(id); err == nil {
			t.Errorf("Listen(%q) was accepted", id)
		}
		if _, err := dialEndpoint(context.Background(), id); err == nil || !strings.Contains(err.Error(), "invalid runtime ID") {
			t.Errorf("dialEndpoint(%q) = %v", id, err)
		}
		if runtime.GOOS != "windows" && filepath.Dir(EndpointPath(id)) != filepath.Dir(EndpointPath("rt_ok")) {
			t.Errorf("EndpointPath(%q) = %q", id, EndpointPath(id))
		}
	}
}
