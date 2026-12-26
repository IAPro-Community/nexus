package browsercontrol

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// Private usage visits never join the project/MCP session registry. The user
// must finish and close the interactive window first. We never attach to an
// existing browser process, relay its screen, export cookies or fill forms.
type UsageBinding struct {
	Provider, Digest, Account, Organization, Email string
}
type UsageEvidence struct {
	Status                  string
	FiveHour, Weekly, Fable bool
	Expires                 int64
}

type UsageVisit struct {
	session  *Session
	expected UsageBinding
	target   string
	done     chan struct{}
}

func privateDir(digest string) (string, error) {
	if !validDigest.MatchString(digest) {
		return "", errors.New("invalid browser scope")
	}
	base, err := config.DataDir()
	if err != nil {
		return "", err
	}
	root := filepath.Join(base, "private-usage")
	dir := filepath.Join(root, digest)
	for _, d := range []string{root, dir} {
		info, err := os.Lstat(d)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("private browser unavailable")
		}
	}
	return dir, nil
}

func UsageLoginState(digest string) string {
	dir, err := privateDir(digest)
	if err != nil {
		return "disconnected"
	}
	if _, err := os.Lstat(filepath.Join(dir, "SingletonLock")); !os.IsNotExist(err) {
		return "busy"
	}
	if _, err := os.Stat(filepath.Join(dir, "Default", "Preferences")); err != nil {
		return "disconnected"
	}
	return "saved"
}

func OpenUsageVisit(ctx context.Context, b UsageBinding) (*UsageVisit, error) {
	target, err := usageWindowTarget(b.Provider, b.Digest)
	if err != nil || b.Account == "" || UsageLoginState(b.Digest) != "saved" {
		return nil, errors.New("private usage browser not ready")
	}
	dir, err := privateDir(b.Digest)
	if err != nil {
		return nil, err
	}
	binary, err := chromeExecutable()
	if err != nil {
		return nil, err
	}
	release, err := reserveUsageDir(dir)
	if err != nil {
		return nil, err
	}
	// A stale port must never be reused to connect to another login.
	portPath := filepath.Join(dir, "DevToolsActivePort")
	if err := os.Remove(portPath); err != nil && !os.IsNotExist(err) {
		release()
		return nil, err
	}
	cmd := exec.CommandContext(ctx, binary, "--user-data-dir="+dir, "--headless=new", "--remote-debugging-port=0", "--remote-debugging-address=127.0.0.1", "--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-sync", "--disable-background-networking", "about:blank")
	if err := cmd.Start(); err != nil {
		release()
		return nil, err
	}
	v := &UsageVisit{session: &Session{cmd: cmd}, expected: b, target: target, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); release(); close(v.done) }()
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			v.Close()
			return nil, ctx.Err()
		case <-timer.C:
			v.Close()
			return nil, errors.New("usage browser startup timeout")
		case <-v.done:
			return nil, errors.New("usage browser closed")
		case <-tick.C:
			raw, err := os.ReadFile(portPath)
			if err != nil {
				continue
			}
			port, _, _ := strings.Cut(string(raw), "\n")
			n, err := strconv.Atoi(port)
			if err != nil || n < 1 || n > 65535 {
				continue
			}
			ws, err := findPage(port)
			if err != nil {
				continue
			}
			v.session.wsURL = ws
			if err = v.session.navigate(ctx, target); err != nil {
				v.Close()
				return nil, err
			}
			return v, nil
		}
	}
}

func (v *UsageVisit) Close() {
	if v.session.cdpConn != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_ = v.session.call(ctx, "Browser.close", nil, nil)
		cancel()
		if v.session.cdpConn != nil {
			_ = v.session.cdpConn.Close()
		}
		select {
		case <-v.done:
			return
		case <-time.After(2 * time.Second):
		}
	}
	_ = v.session.cmd.Process.Kill()
	<-v.done
}

//go:embed usage_evidence.js
var usageEvidenceJS string

func (v *UsageVisit) check(ctx context.Context, step string, prior UsageEvidence) UsageEvidence {
	// Only the fixed, reviewed predicate is evaluated. Identity comparisons
	// are restricted to the official origin and no page text is returned.
	var tree struct {
		FrameTree struct{ Frame struct{ ID, URL string } }
	}
	if err := v.session.call(ctx, "Page.getFrameTree", nil, &tree); err != nil {
		return UsageEvidence{Status: "unknown"}
	}
	frame := tree.FrameTree.Frame
	if frame.URL == "about:blank" {
		return UsageEvidence{Status: "loading"}
	}
	if frame.ID == "" || strings.TrimSuffix(frame.URL, "/") != v.target {
		return UsageEvidence{Status: "login"}
	}
	var world struct{ ExecutionContextID int }
	if err := v.session.call(ctx, "Page.createIsolatedWorld", map[string]any{"frameId": frame.ID, "worldName": "nexus-private-usage"}, &world); err != nil || world.ExecutionContextID == 0 {
		return UsageEvidence{Status: "unknown"}
	}
	args, _ := json.Marshal([]any{v.target, v.expected.Account, v.expected.Organization, v.expected.Email, step, prior})
	var result struct{ Result struct{ Value UsageEvidence } }
	if err := v.session.call(ctx, "Runtime.evaluate", map[string]any{"expression": "(" + usageEvidenceJS + ")(..." + string(args) + ")", "contextId": world.ExecutionContextID, "returnByValue": true}, &result); err != nil || result.Result.Value.Status == "" {
		return UsageEvidence{Status: "unknown"}
	}
	return result.Result.Value
}

func (v *UsageVisit) Evidence(ctx context.Context) UsageEvidence {
	last := UsageEvidence{Status: "unverified"}
	for i := 0; i < 18; i++ {
		e := v.check(ctx, "read", UsageEvidence{})
		last = e
		if (e.Status != "verified" || i >= 8) && e.Status != "loading" && e.Status != "organization" && e.Status != "account" && e.Status != "challenge" {
			return e
		}
		select {
		case <-ctx.Done():
			return UsageEvidence{Status: "unknown"}
		case <-time.After(400 * time.Millisecond):
		}
	}
	return last
}

func (v *UsageVisit) ConfirmFreeReset(ctx context.Context, prior UsageEvidence) string {
	if prior.Status != "offer" {
		return "refused"
	}
	// The first click is already a possible mutation. Never retry it on timeout.
	if v.check(ctx, "open", prior).Status != "opened" {
		return "uncertain"
	}
	for i := 0; i < 12; i++ {
		select {
		case <-ctx.Done():
			return "uncertain"
		case <-time.After(300 * time.Millisecond):
		}
		e := v.check(ctx, "confirm", prior)
		if e.Status == "waiting" {
			continue
		}
		if e.Status == "sent" {
			select {
			case <-ctx.Done():
			case <-time.After(1500 * time.Millisecond):
			}
		}
		return "uncertain" // a separate read must verify both balance and recovery
	}
	return "uncertain"
}
