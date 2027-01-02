package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// WindowsWebviewUserDataPath returns a per-surface WebView2 profile under the
// user's local cache directory. An empty result preserves Wails' platform default.
func WindowsWebviewUserDataPath(surface string) string {
	if runtime.GOOS != "windows" {
		return ""
	}

	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return webviewUserDataPath(cacheRoot, surface)
}

func webviewUserDataPath(cacheRoot, surface string) string {
	cacheRoot = strings.TrimSpace(cacheRoot)
	surface = strings.ToLower(strings.TrimSpace(surface))
	if cacheRoot == "" {
		return ""
	}
	switch surface {
	case "desktop", "hud", "hud-v2":
		return filepath.Join(cacheRoot, "IAPro", "Nexus", surface, "WebView2")
	default:
		return ""
	}
}
