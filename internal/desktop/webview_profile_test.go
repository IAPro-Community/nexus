package desktop

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestWebviewUserDataPathIsIsolatedBySurface(t *testing.T) {
	cacheRoot := filepath.Join(t.TempDir(), "local-cache")

	for _, surface := range []string{"desktop", "hud", "hud-v2"} {
		want := filepath.Join(cacheRoot, "IAPro", "Nexus", surface, "WebView2")
		if got := webviewUserDataPath(cacheRoot, surface); got != want {
			t.Errorf("profile for %q = %q, want %q", surface, got, want)
		}
	}
}

func TestWebviewUserDataPathRejectsMissingRootAndUnknownSurface(t *testing.T) {
	if got := webviewUserDataPath("", "desktop"); got != "" {
		t.Fatalf("missing cache root returned %q", got)
	}
	for _, surface := range []string{"unknown", "hud-v3", "../hud-v2", "hud-v2/extra", `hud-v2\extra`} {
		if got := webviewUserDataPath(t.TempDir(), surface); got != "" {
			t.Errorf("unexpected profile for %q: %q", surface, got)
		}
	}
}

func TestWindowsWebviewUserDataPathUsesLocalAppData(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows local cache mapping")
	}

	cacheRoot := t.TempDir()
	t.Setenv("LOCALAPPDATA", cacheRoot)

	nexPath := filepath.Join(cacheRoot, "IAPro", "Nexus", "hud-v2", "WebView2")
	if got := WindowsWebviewUserDataPath(" HUD-V2 "); got != nexPath {
		t.Errorf("Windows NEX WebView2 path = %q, want %q", got, nexPath)
	}
	want := filepath.Join(cacheRoot, "IAPro", "Nexus", "desktop", "WebView2")
	if got := WindowsWebviewUserDataPath("Desktop"); got != want {
		t.Fatalf("Windows desktop WebView2 path = %q, want %q", got, want)
	}
}
