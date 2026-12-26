package spec

import (
	"errors"
	"sync"
	"testing"
)

func TestVersionNamesOtherProduct(t *testing.T) {
	for out, want := range map[string]bool{
		"grok 1.0.92 (b06756fd6256) [stable]\n": true,
		"claude 2.1.0":                          true,
		"2025.09.18-7ae6800\n":                  false,
		"v1.2.3":                                false,
		"cursor-agent 1.4.0":                    false,
		"Cursor Agent 2025.10.01":               false,
		"":                                      false,
	} {
		if got := versionNamesOtherProduct(out); got != want {
			t.Errorf("versionNamesOtherProduct(%q) = %v, want %v", out, got, want)
		}
	}
}

func stubCursorLookup(t *testing.T, found map[string]string, versions map[string]string) {
	t.Helper()
	prevLook, prevProbe := BinaryLookPath, cursorVersionProbe
	BinaryLookPath = func(name string) (string, error) {
		if path, ok := found[name]; ok {
			return path, nil
		}
		return "", errors.New("not found")
	}
	cursorVersionProbe = func(path string) string { return versions[path] }
	cursorAgentVerdicts = sync.Map{}
	t.Cleanup(func() {
		BinaryLookPath, cursorVersionProbe = prevLook, prevProbe
		cursorAgentVerdicts = sync.Map{}
	})
}

func TestCursorRejectsForeignAgentBinary(t *testing.T) {
	stubCursorLookup(t,
		map[string]string{"agent": `C:\Users\u\.grok\bin\agent.exe`},
		map[string]string{`C:\Users\u\.grok\bin\agent.exe`: "grok 1.0.92 (b06756fd6256) [stable]"},
	)
	if bin, err := MustGet("cursor").ResolveBinary(); err == nil {
		t.Fatalf("cursor resolved Grok's agent binary %q", bin)
	}
}

func TestCursorAcceptsCursorAgentAlias(t *testing.T) {
	stubCursorLookup(t,
		map[string]string{"agent": "/home/u/.local/bin/agent"},
		map[string]string{"/home/u/.local/bin/agent": "2025.09.18-7ae6800"},
	)
	if bin, err := MustGet("cursor").ResolveBinary(); err != nil || bin != "/home/u/.local/bin/agent" {
		t.Fatalf("cursor agent alias rejected: %q, %v", bin, err)
	}
}

func TestCursorPrefersExplicitCursorAgent(t *testing.T) {
	stubCursorLookup(t,
		map[string]string{"cursor-agent": "/usr/local/bin/cursor-agent", "agent": "/opt/grok/agent"},
		map[string]string{"/opt/grok/agent": "grok 1.0.92"},
	)
	if bin, err := MustGet("cursor").ResolveBinary(); err != nil || bin != "/usr/local/bin/cursor-agent" {
		t.Fatalf("explicit cursor-agent not preferred: %q, %v", bin, err)
	}
}
