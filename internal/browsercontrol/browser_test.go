package browsercontrol

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNormalizeURL(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"localhost:3000", "http://localhost:3000"},
		{"localhost:3000/app", "http://localhost:3000/app"},
		{"127.0.0.1:8080", "http://127.0.0.1:8080"},
		{"0.0.0.0:4000", "http://0.0.0.0:4000"},
		{"[::1]:3000", "http://[::1]:3000"},
		{"google.com", "https://google.com"},
		{"google.com/search?q=nexus", "https://google.com/search?q=nexus"},
		{"http://localhost:3000", "http://localhost:3000"},
		{"https://example.org", "https://example.org"},
		{"//example.org/path", "https://example.org/path"},
		{"   ", ""},
	}
	for _, tc := range cases {
		got := NormalizeURL(tc.input)
		if got != tc.expected {
			t.Errorf("NormalizeURL(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestValidURL(t *testing.T) {
	for _, raw := range []string{
		"http://localhost:3000", "https://example.org/path?q=1", "http://127.0.0.1:8080",
		"localhost:3000", "127.0.0.1:8080", "example.org",
	} {
		if err := ValidURL(raw); err != nil {
			t.Errorf("%q should be valid: %v", raw, err)
		}
	}
	for _, raw := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "http://", "https://user:pass@example.org", "about:blank", "ftp://example.org"} {
		if err := ValidURL(raw); err == nil {
			t.Errorf("%q should be rejected", raw)
		}
	}
}

func TestBrowserPublicURLAndSnapshotRedactSecrets(t *testing.T) {
	unsafeURL := "https://user:pass@example.test/app?view=compact&access_token=private-token&code=oauth-code#fragment-secret"
	cleanURL := publicURL(unsafeURL)
	for _, secret := range []string{"user", "pass", "private-token", "oauth-code", "fragment-secret"} {
		if strings.Contains(cleanURL, secret) {
			t.Fatalf("public URL leaked %q: %s", secret, cleanURL)
		}
	}
	if !strings.Contains(cleanURL, "view=compact") || !strings.Contains(cleanURL, "access_token=%5BREDACTED%5D") {
		t.Fatalf("public URL removed useful non-sensitive context or failed to redact: %s", cleanURL)
	}

	input := json.RawMessage(`{"url":"` + unsafeURL + `","title":"Preview","text":"Authorization: Bearer oauth-secret-value; contact person@example.test; key sk-12345678901234567890","elements":[{"label":"password=visible-secret","text":"safe label"}]}`)
	clean, err := sanitizeSnapshotJSON(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private-token", "oauth-code", "fragment-secret", "oauth-secret-value", "person@example.test", "sk-12345678901234567890", "visible-secret"} {
		if strings.Contains(string(clean), secret) {
			t.Fatalf("sanitized snapshot leaked %q: %s", secret, clean)
		}
	}
	if !strings.Contains(string(clean), "[REDACTED_EMAIL]") || !strings.Contains(string(clean), "[REDACTED_TOKEN]") {
		t.Fatalf("snapshot redaction markers missing: %s", clean)
	}
}

func TestManagerEmptyAndClose(t *testing.T) {
	m := NewManager()
	if got := m.List(""); len(got) != 0 {
		t.Fatalf("new manager has sessions: %d", len(got))
	}
	if m.Close("not-exists") {
		t.Fatal("closing unknown session returned true")
	}
	m.Shutdown()
}

func TestPersistentBrowserProfileDirectoryAndClosePreservation(t *testing.T) {
	root := t.TempDir()
	m := NewManager()
	m.SetProfileRoot(root)

	dir, ok, release, err := m.reservePersistentProfileDir("../proj/a", "browser:proj:slot/1")
	if err != nil || !ok {
		t.Fatalf("reservePersistentProfileDir failed: ok=%v err=%v", ok, err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no Unix permission bits; Go always reports 0777 for directories.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("profile directory mode = %04o, want 0700", info.Mode().Perm())
	}
	if !strings.HasPrefix(dir, filepath.Clean(root)+string(os.PathSeparator)) {
		t.Fatalf("profile dir escaped root: %s", dir)
	}
	if err := os.WriteFile(filepath.Join(dir, "SingletonLock"), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Cookies"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "DevToolsActivePort"), []byte("9222\n/stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	release()
	// A new reservation clears the stale DevTools discovery hint, preserves
	// Chromium singleton markers, and keeps the rest of the profile intact.
	dir2, ok, release, err := m.reservePersistentProfileDir("../proj/a", "browser:proj:slot/1")
	if err != nil || !ok || dir2 != dir {
		t.Fatalf("expected same persistent dir, got %q ok=%v err=%v", dir2, ok, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "SingletonLock")); err != nil {
		t.Fatalf("expected Chromium SingletonLock marker to be preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "DevToolsActivePort")); !os.IsNotExist(err) {
		t.Fatalf("expected stale DevToolsActivePort to be cleared")
	}
	if _, err := os.Stat(filepath.Join(dir, "Cookies")); err != nil {
		t.Fatalf("expected Cookies to be preserved: %v", err)
	}
	release()

	// Active session keeps its persistent dir intact and blocks duplicate reuse
	// without deleting files that might belong to the running Chromium process.
	m.sessions["sess-persistent"] = &Session{info: Info{ID: "sess-persistent"}, directory: dir, persistent: true}
	activeLock := filepath.Join(dir, "SingletonLock")
	if err := os.WriteFile(activeLock, []byte("active"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, reused, _, err := m.reservePersistentProfileDir("../proj/a", "browser:proj:slot/1"); err != nil || reused {
		t.Fatalf("expected in-use persistent profile to refuse concurrent reuse")
	}
	if _, err := os.Stat(activeLock); err != nil {
		t.Fatalf("in-use profile lock was removed: %v", err)
	}
	if !m.Close("sess-persistent") {
		t.Fatal("expected Close to return true")
	}
	if _, err := os.Stat(filepath.Join(dir, "Cookies")); err != nil {
		t.Fatalf("expected persistent profile to survive Close: %v", err)
	}

	// Ephemeral session directory is removed on Close.
	ephDir := t.TempDir()
	m.sessions["sess-ephemeral"] = &Session{info: Info{ID: "sess-ephemeral"}, directory: ephDir, persistent: false}
	if !m.Close("sess-ephemeral") {
		t.Fatal("expected Close on ephemeral session to return true")
	}
	if _, err := os.Stat(ephDir); !os.IsNotExist(err) {
		t.Fatalf("expected ephemeral dir to be removed on Close")
	}
}

func TestPersistentBrowserProfileReservationIsAtomic(t *testing.T) {
	m := NewManager()
	m.SetProfileRoot(t.TempDir())

	const contenders = 24
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	var acquired int
	var releases []func()
	var firstErr error
	for range contenders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, ok, release, err := m.reservePersistentProfileDir("project", "profile")
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = err
			}
			if ok {
				acquired++
				releases = append(releases, release)
			}
		}()
	}
	close(start)
	wg.Wait()
	for _, release := range releases {
		release()
	}
	if firstErr != nil {
		t.Fatalf("profile reservation failed: %v", firstErr)
	}
	if acquired != 1 {
		t.Fatalf("concurrent reservations acquired profile %d times, want exactly once", acquired)
	}
}

func TestPersistentBrowserProfileReservationCoordinatesManagers(t *testing.T) {
	root := t.TempDir()
	first := NewManager()
	second := NewManager()
	first.SetProfileRoot(root)
	second.SetProfileRoot(root)

	dir, ok, releaseFirst, err := first.reservePersistentProfileDir("project", "profile")
	if err != nil || !ok {
		t.Fatalf("first manager could not reserve profile: ok=%v err=%v", ok, err)
	}
	t.Cleanup(releaseFirst)
	first.sessions["persistent"] = &Session{
		info:           Info{ID: "persistent"},
		directory:      dir,
		persistent:     true,
		profileRelease: releaseFirst,
	}

	activeChromiumLock := filepath.Join(dir, "SingletonLock")
	if err := os.WriteFile(activeChromiumLock, []byte("active"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok, _, err := second.reservePersistentProfileDir("project", "profile"); err == nil || ok {
		t.Fatalf("second manager acquired a profile while the first held its OS lock: ok=%v err=%v", ok, err)
	}
	if _, err := os.Stat(activeChromiumLock); err != nil {
		t.Fatalf("second manager removed a Chromium lock owned by the first: %v", err)
	}

	if !first.Close("persistent") {
		t.Fatal("first manager did not close its persistent session")
	}
	secondDir, ok, releaseSecond, err := second.reservePersistentProfileDir("project", "profile")
	if err != nil || !ok || secondDir != dir {
		t.Fatalf("second manager could not reserve released profile: dir=%q ok=%v err=%v", secondDir, ok, err)
	}
	defer releaseSecond()
	if _, err := os.Stat(activeChromiumLock); err != nil {
		t.Fatalf("Chromium singleton marker was removed after manager close: %v", err)
	}
}

func TestPersistentBrowserProfileLockHelper(t *testing.T) {
	root := os.Getenv("NEXUS_TEST_BROWSER_PROFILE_LOCK_ROOT")
	ready := os.Getenv("NEXUS_TEST_BROWSER_PROFILE_LOCK_READY")
	if root == "" || ready == "" {
		t.Skip("subprocess helper only")
	}

	manager := NewManager()
	manager.SetProfileRoot(root)
	_, ok, release, err := manager.reservePersistentProfileDir("project", "profile")
	if err != nil || !ok {
		t.Fatalf("child manager could not reserve profile: ok=%v err=%v", ok, err)
	}
	defer release()
	if err := os.WriteFile(ready, []byte("ready"), 0o600); err != nil {
		t.Fatal(err)
	}
	var releaseSignal [1]byte
	_, _ = os.Stdin.Read(releaseSignal[:])
}

func TestPersistentBrowserProfileLockCoordinatesProcesses(t *testing.T) {
	root := t.TempDir()
	ready := filepath.Join(root, "child-ready")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPersistentBrowserProfileLockHelper$")
	command.Env = append(os.Environ(),
		"NEXUS_TEST_BROWSER_PROFILE_LOCK_ROOT="+root,
		"NEXUS_TEST_BROWSER_PROFILE_LOCK_READY="+ready,
	)
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	waited := false
	defer func() {
		_ = stdin.Close()
		if !waited {
			if command.Process != nil {
				_ = command.Process.Kill()
			}
			<-done
		}
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		select {
		case err := <-done:
			waited = true
			t.Fatalf("profile-lock child exited before acquiring lock: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("profile-lock child did not acquire the lock in time")
		}
		time.Sleep(10 * time.Millisecond)
	}

	dir := filepath.Join(root, sanitizeProfileSegment("project"), sanitizeProfileSegment("profile"))
	activeChromiumLock := filepath.Join(dir, "SingletonLock")
	if err := os.WriteFile(activeChromiumLock, []byte("active"), 0o600); err != nil {
		t.Fatal(err)
	}
	manager := NewManager()
	manager.SetProfileRoot(root)
	if _, ok, _, err := manager.reservePersistentProfileDir("project", "profile"); err == nil || ok {
		t.Fatalf("parent manager acquired a profile locked by another process: ok=%v err=%v", ok, err)
	}
	if _, err := os.Stat(activeChromiumLock); err != nil {
		t.Fatalf("parent removed a Chromium lock owned by another process: %v", err)
	}

	if err := command.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = stdin.Close()
	if err := <-done; err == nil {
		waited = true
		t.Fatal("profile-lock child unexpectedly exited cleanly instead of simulating manager death")
	}
	waited = true
	_, ok, release, err := manager.reservePersistentProfileDir("project", "profile")
	if err != nil || !ok {
		t.Fatalf("parent could not reserve a released profile: ok=%v err=%v", ok, err)
	}
	defer release()
	if _, err := os.Stat(activeChromiumLock); err != nil {
		t.Fatalf("orphaned Chromium singleton marker was removed after manager death: %v", err)
	}
}

func TestPersistentBrowserProfileRejectsLockSymlink(t *testing.T) {
	root := t.TempDir()
	manager := NewManager()
	manager.SetProfileRoot(root)
	profileDir := filepath.Join(root, sanitizeProfileSegment("project"), sanitizeProfileSegment("profile"))
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "outside-lock-target")
	if err := os.Symlink(target, filepath.Join(profileDir, ".nexus-profile.lock")); err != nil {
		t.Skipf("symlinks are unavailable in this environment: %v", err)
	}
	if _, ok, release, err := manager.reservePersistentProfileDir("project", "profile"); err == nil || ok {
		if release != nil {
			release()
		}
		t.Fatalf("profile lock symlink was accepted: ok=%v err=%v", ok, err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("opening a dangling lock symlink created its target: %v", err)
	}
}

func TestPersistentBrowserProfileFailsClosedWhenDevToolsPortCannotBeRemoved(t *testing.T) {
	root := t.TempDir()
	manager := NewManager()
	manager.SetProfileRoot(root)
	dir, ok, release, err := manager.reservePersistentProfileDir("project", "profile")
	if err != nil || !ok {
		t.Fatalf("initial reservation failed: ok=%v err=%v", ok, err)
	}
	t.Cleanup(release)
	profileLock := filepath.Join(dir, "SingletonLock")
	if err := os.WriteFile(profileLock, []byte("live chromium"), 0o600); err != nil {
		release()
		t.Fatal(err)
	}
	release()

	portPath := filepath.Join(dir, "DevToolsActivePort")
	if err := os.Mkdir(portPath, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(portPath, "held"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok, release, err := manager.reservePersistentProfileDir("project", "profile"); err == nil || ok {
		if release != nil {
			release()
		}
		t.Fatalf("reservation succeeded with an unremovable DevToolsActivePort path: ok=%v err=%v", ok, err)
	}
	if _, err := os.Stat(profileLock); err != nil {
		t.Fatalf("Chromium SingletonLock marker was removed on failed reservation: %v", err)
	}

	if err := os.RemoveAll(portPath); err != nil {
		t.Fatal(err)
	}
	if _, ok, release, err := manager.reservePersistentProfileDir("project", "profile"); err != nil || !ok {
		if release != nil {
			release()
		}
		t.Fatalf("reservation did not recover after stale DevTools path removal: ok=%v err=%v", ok, err)
	} else {
		release()
	}
}

func TestPersistentBrowserProfileRepairsPermissions(t *testing.T) {
	root := t.TempDir()
	m := NewManager()
	m.SetProfileRoot(root)

	profileDir := filepath.Join(root, sanitizeProfileSegment("project"), sanitizeProfileSegment("profile"))
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(profileDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dir, ok, release, err := m.reservePersistentProfileDir("project", "profile")
	if err != nil || !ok {
		t.Fatalf("reserve existing profile failed: ok=%v err=%v", ok, err)
	}
	defer release()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no Unix permission bits; Go always reports 0777 for directories.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("existing profile directory mode = %04o, want 0700", info.Mode().Perm())
	}
}

// A remote session cannot mutate the viewport while the desktop holds a lease.
func TestExclusiveControlLease(t *testing.T) {
	s := &Session{}
	if ok, _ := s.AcquireControl("desktop"); !ok {
		t.Fatal("desktop did not get lease")
	}
	if !s.CanControl("desktop") || s.CanControl("phone") {
		t.Fatal("lease is not exclusive")
	}
	if ok, _ := s.AcquireControl("phone"); ok {
		t.Fatal("phone stole active desktop lease")
	}
	s.ReleaseControl("phone")
	if !s.CanControl("desktop") {
		t.Fatal("different device released owner")
	}
	s.ReleaseControl("desktop")
	if ok, _ := s.AcquireControl("phone"); !ok {
		t.Fatal("phone cannot take released lease")
	}
	s.mu.Lock()
	s.controllerUntil = time.Now().Add(-time.Second)
	s.mu.Unlock()
	if s.CanControl("phone") {
		t.Fatal("expired lease remains active")
	}
	if ok, _ := s.AcquireControl("desktop"); !ok {
		t.Fatal("expired lease not recoverable")
	}
}

func TestChromiumSmokeOptional(t *testing.T) {
	if os.Getenv("NEXUS_BROWSER_INTEGRATION") != "1" {
		t.Skip("set NEXUS_BROWSER_INTEGRATION=1 for real Chromium smoke test")
	}
	if _, err := chromeExecutable(); err != nil {
		t.Skipf("no Chromium available: %v", err)
	}
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><button id="action" onclick="this.innerText='Clicked'">Initial</button><h1>Nexus Browser Smoke</h1><input id="login" type="password"><button id="signIn" onclick="document.getElementById('logged').textContent='Authenticated'">Sign in</button><p id="logged"></p></body></html>`))
	}))
	defer local.Close()
	m := NewManager()
	defer m.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	info, err := m.Create(ctx, "p-test", local.URL)
	if err != nil {
		t.Fatalf("create Chromium: %v", err)
	}
	s, ok := m.Get(info.ID)
	if !ok {
		t.Fatal("created session missing")
	}
	if ok, _ := s.AcquireControl("actor"); !ok {
		t.Fatal("no control")
	}
	deadline := time.Now().Add(8 * time.Second)
	var snapshot string
	for time.Now().Before(deadline) {
		data, readErr := s.Snapshot(ctx)
		if readErr == nil {
			snapshot = string(data)
		}
		if strings.Contains(snapshot, "Nexus Browser Smoke") {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !strings.Contains(snapshot, "Nexus Browser Smoke") {
		t.Fatalf("page not loaded: %s", snapshot)
	}
	if _, err := s.Screenshot(ctx); err != nil {
		t.Fatalf("screenshot: %v", err)
	}
	frames, unsubscribe, err := s.SubscribeFrames()
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer unsubscribe()
	time.Sleep(300 * time.Millisecond)
	if _, err := s.Do(ctx, Action{Type: "reload"}); err != nil {
		t.Fatalf("reload: %v", err)
	}
	select {
	case data := <-frames:
		if len(data) < 100 {
			t.Fatal("empty or invalid CDP screencast frame")
		}
	case <-time.After(7 * time.Second):
		t.Fatal("Chromium screencast did not deliver a live frame")
	}
	if _, err := s.Do(ctx, Action{Type: "wait_selector", Selector: "#action", TimeoutMS: 4000}); err != nil {
		t.Fatalf("wait for action button: %v", err)
	}
	if _, err := s.Do(ctx, Action{Type: "viewport", Width: 390, Height: 844}); err != nil {
		t.Fatalf("mobile viewport: %v", err)
	}
	if state := s.Info(); state.Width != 390 || state.Height != 844 {
		t.Fatalf("viewport state not updated: %+v", state)
	}
	if _, err := s.Do(ctx, Action{Type: "click_selector", Selector: "#action"}); err != nil {
		t.Fatalf("semantic click: %v", err)
	}
	after, err := s.Snapshot(ctx)
	if err != nil || !strings.Contains(string(after), "Clicked") {
		t.Fatalf("semantic click did not update page: %v (%s)", err, after)
	}
	// Exercise the complete human-in-the-loop flow against real Chromium:
	// an agent requests help, cannot see the private step, and can only
	// resume after the human explicitly completes it.
	s.ReleaseControl("actor")
	grant, token, err := m.IssueAgentGrant(info.ID, "Codex smoke")
	if err != nil {
		t.Fatalf("grant: %v", err)
	}
	if _, resolved, valid := m.ResolveAgentGrant(token); !valid || resolved != s {
		t.Fatal("agent grant did not resolve to the existing browser")
	}
	if ok, reason := s.AcquireAgentControl(grant.Actor); !ok {
		t.Fatalf("agent control: %s", reason)
	}
	if _, err := s.RequestHuman(grant.Actor, "Complete test login"); err != nil {
		t.Fatalf("request human: %v", err)
	}
	if _, err := s.ScreenshotAs(ctx, grant.Actor); err == nil {
		t.Fatal("agent screenshot allowed during private human login")
	}
	if _, err := s.BeginHuman("human:integration"); err != nil {
		t.Fatalf("human takeover: %v", err)
	}
	if _, err := s.DoAs(ctx, "human:integration", Action{Type: "fill_selector", Selector: "#login", Text: "secret-123"}); err != nil {
		t.Fatalf("human password entry: %v", err)
	}
	if _, err := s.DoAs(ctx, "human:integration", Action{Type: "click_selector", Selector: "#signIn"}); err != nil {
		t.Fatalf("human sign in: %v", err)
	}
	if _, err := s.FinishHuman("human:integration"); err != nil {
		t.Fatalf("finish human: %v", err)
	}
	if ok, reason := s.AcquireAgentControl(grant.Actor); !ok {
		t.Fatalf("agent resume: %s", reason)
	}
	verified, err := s.SnapshotAs(ctx, grant.Actor)
	if err != nil || !strings.Contains(string(verified), "Authenticated") || strings.Contains(string(verified), "secret-123") {
		t.Fatalf("resume did not preserve authenticated state or leaked credentials: %v %s", err, verified)
	}
	if !m.RevokeAgentGrant(info.ID, grant.ID) {
		t.Fatal("revoke failed")
	}
	if _, _, valid := m.ResolveAgentGrant(token); valid {
		t.Fatal("revoked token accepted")
	}
	if !m.Close(info.ID) {
		t.Fatal("session did not close")
	}
	if _, ok := m.Get(info.ID); ok {
		t.Fatal("closed session retained")
	}
}

func TestChromiumGoogleSearchAntiBot(t *testing.T) {
	if os.Getenv("NEXUS_BROWSER_INTEGRATION") != "1" {
		t.Skip("set NEXUS_BROWSER_INTEGRATION=1 for live anti-bot test")
	}
	if _, err := chromeExecutable(); err != nil {
		t.Skipf("no Chromium available: %v", err)
	}
	m := NewManager()
	defer m.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Test Google image search which previously failed with unusual traffic / CAPTCHA
	info, err := m.Create(ctx, "p-antibot", "https://www.google.com/search?tbm=isch&q=aurora+boreal")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	s, ok := m.Get(info.ID)
	if !ok {
		t.Fatal("session not found")
	}
	time.Sleep(3 * time.Second)
	snap, err := s.Snapshot(ctx)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	text := string(snap)
	if strings.Contains(text, "unusual traffic") || strings.Contains(text, "reCAPTCHA") || strings.Contains(s.Info().URL, "/sorry/index") {
		t.Fatalf("CAPTCHA or unusual traffic detected! text: %s, url: %s", text, s.Info().URL)
	}
}
