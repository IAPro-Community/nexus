package browsercontrol

import (
	"errors"
	"html/template"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// UsageWindow is intentionally human-only. No debugging port, MCP grant,
// recording or agent page access is created for a login or a billing screen.
// A new account generation receives a different browser profile. Chromium's
// own single-profile lock serializes opens without copying the host login.
func UsageWindow(provider, scopeDigest, profileName string) error {
	target, err := usageWindowTarget(provider, scopeDigest)
	if err != nil {
		return err
	}
	binary, err := chromeExecutable()
	if err != nil {
		return err
	}
	base, err := config.DataDir()
	if err != nil {
		return err
	}
	root := filepath.Join(base, "private-usage")
	dir := filepath.Join(root, scopeDigest)
	for _, d := range []string{root, dir} {
		if err := os.Mkdir(d, 0700); err != nil && !os.IsExist(err) {
			return err
		}
		if info, err := os.Lstat(d); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("invalid usage directory")
		}
		if err := os.Chmod(d, 0700); err != nil {
			return err
		}
	}
	release, err := reserveUsageDir(dir)
	if err != nil {
		return err
	}
	start, path, err := usageStart(dir, profileName, target)
	if err != nil {
		release()
		return err
	}
	cleanup := func() { _ = os.Remove(path); release() }
	cmd := exec.Command(binary, "--user-data-dir="+dir, "--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync", "--app="+start)
	if err := cmd.Start(); err != nil {
		cleanup()
		return err
	}
	go func() { _ = cmd.Wait(); cleanup() }()
	return nil
}

var validDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)

func usageWindowTarget(provider, digest string) (string, error) {
	if !validDigest.MatchString(digest) {
		return "", errors.New("invalid account scope")
	}
	switch provider {
	case "claude":
		return "https://claude.ai/settings/usage", nil
	case "codex":
		return "https://chatgpt.com/codex/settings/usage", nil
	default:
		return "", errors.New("unsupported provider")
	}
}

// The OS releases this lock on process exit. Chromium's own lock also
// protects sessions that outlive a Nexus restart.
func reserveUsageDir(dir string) (func(), error) {
	f, err := os.OpenFile(filepath.Join(dir, ".nexus-usage.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	release := func() { _ = f.Close() }
	if err = tryUsageLock(f); err != nil {
		release()
		return nil, err
	}
	if _, err = os.Lstat(filepath.Join(dir, "SingletonLock")); !os.IsNotExist(err) {
		release()
		return nil, errors.New("usage browser already open")
	}
	return release, nil
}

func usageStart(dir, name, target string) (string, string, error) {
	page, err := os.CreateTemp(dir, "nexus-*.html")
	if err != nil {
		return "", "", err
	}
	tpl := template.Must(template.New("login").Parse(`<!doctype html><html lang="{{.Lang}}"><meta charset="UTF-8"><meta name="color-scheme" content="light dark"><meta name="referrer" content="no-referrer"><title>Nexus · {{.Name}}</title><main><h1>Nexus · {{.Name}}</h1><p>{{.Intro}}</p><h2><a rel="noreferrer" href="{{.URL}}">{{.Open}} {{.URL}}</a></h2><p>{{.Close}}</p></main></html>`))
	err = tpl.Execute(page, struct{ Lang, Name, URL, Intro, Open, Close string }{localization.Current(), name, target, localization.T("resets.window"), localization.T("resets.open"), localization.T("resets.close")})
	if closeErr := page.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(page.Name())
		return "", "", err
	}
	path := filepath.ToSlash(page.Name())
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String(), page.Name(), nil
}
