package sandbox

import (
	"os"
	"testing"
)

// The helper of the sandbox is this same executable. Without this, every launch
// of a test would start the whole suite again inside the workspace.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == helperLaunchArgs[0] {
		code, _ := RunHelper(os.Args[2:])
		os.Exit(code)
	}
	os.Exit(m.Run())
}
