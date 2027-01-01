package sandbox

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type sandboxHome struct {
	t       *testing.T
	dir     string
	profile string
}

func newSandboxHome(t *testing.T) *sandboxHome {
	t.Helper()
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnly) {
		t.Skip("bwrap not available on this host")
	}
	home := &sandboxHome{t: t, dir: shortHome(t)}
	t.Setenv("NEXUS_REAL_HOME", home.dir)
	t.Setenv("NEXUS_DATA_DIR", filepath.Join(home.dir, "d"))
	t.Setenv("NEXUS_STATE_DIR", filepath.Join(home.dir, "s"))
	t.Setenv("NEXUS_CONFIG_DIR", filepath.Join(home.dir, "c"))
	home.profile = filepath.Dir(home.write("", "d", "p", "home", "x"))
	return home
}

func (h *sandboxHome) write(content string, parts ...string) string {
	h.t.Helper()
	path := filepath.Join(append([]string{h.dir}, parts...)...)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		h.t.Fatal(err)
	}
	return path
}

func (h *sandboxHome) command(workspace, path, binary string, args ...string) (*exec.Cmd, *bytes.Buffer) {
	h.t.Helper()
	spec, wrapped, env, err := BuildSandbox(SandboxWorkspaceWrite, workspace, binary, args, []string{"HOME=" + h.profile, "PATH=" + path})
	if err != nil {
		h.t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := exec.Command(spec.Binary, wrapped...)
	cmd.Env, cmd.Stdout, cmd.Stderr = env, &out, &out
	return cmd, &out
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			return
		}
	}
	t.Fatalf("%s did not appear", path)
}

// Programs renew a credential by writing another file and renaming it.
func TestBwrapSandboxKeepsARenewedCredentialHidden(t *testing.T) {
	home := newSandboxHome(t)
	secret := home.write("SEGREDO-1", ".codex", "auth.json")
	home.write("SEGREDO-0", ".codex", "config.toml.bak")
	home.write("historico", ".codex", "history.jsonl")
	home.write("", ".gemini", "outro")
	workspace := physicalTempDir(t)
	folder := filepath.Dir(secret)
	cmd, out := home.command(workspace, "/usr/bin:/bin", "/bin/sh", "-c",
		"cat "+folder+"/*; touch "+folder+"/novo; touch ready; while [ ! -e go ]; do sleep 0.05; done; cat "+folder+"/* "+home.dir+"/.gemini/*")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitForFile(t, filepath.Join(workspace, "ready"))
	if err := os.Rename(home.write("SEGREDO-2", ".codex", "auth.json.tmp"), secret); err != nil {
		t.Fatal(err)
	}
	// Signing in during the mission creates a credential that did not exist.
	home.write("SEGREDO-3", ".gemini", "oauth_creds.json")
	if err := os.WriteFile(filepath.Join(workspace, "go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if strings.Contains(out.String(), "SEGREDO") || !strings.Contains(out.String(), "historico") {
		t.Fatalf("the credential must stay hidden and the history visible:\n%s", out)
	}
	if !strings.Contains(out.String(), "novo") {
		t.Fatalf("the folder of the provider must be read-only:\n%s", out)
	}
}

// nvm and "yarn global" install under ~/.config, which is hidden.
func TestBwrapSandboxStartsAProgramInstalledInAHiddenFolder(t *testing.T) {
	home := newSandboxHome(t)
	home.write("SEGREDO", ".config", "gh", "hosts.yml")
	version := []string{".config", "nvm", "versions", "v22"}
	put := func(content string, parts ...string) string {
		return home.write(content, append(append([]string{}, version...), parts...)...)
	}
	node := put("#!/bin/sh\nexec /bin/sh \"$@\"\n", "bin", "node")
	library := put("echo ABRIU\n", "lib", "node_modules", "ia", "lib.sh")
	put("#!/usr/bin/env node\n. "+library+"\ncat "+home.dir+"/.config/gh/hosts.yml\n", "lib", "node_modules", "ia", "cli.js")
	program := filepath.Join(filepath.Dir(node), "ia")
	if err := os.Symlink("../lib/node_modules/ia/cli.js", program); err != nil {
		t.Fatal(err)
	}
	cmd, out := home.command(physicalTempDir(t), filepath.Dir(node)+":/usr/bin:/bin", program)
	_ = cmd.Run()
	if !strings.Contains(out.String(), "ABRIU") || strings.Contains(out.String(), "SEGREDO") {
		t.Fatalf("the program must start and see only its installation:\n%s", out)
	}
}

func TestBwrapSandboxHidesCredentialsInsideAWorkspaceThatIsTheHome(t *testing.T) {
	home := newSandboxHome(t)
	ssh, codex := home.write("SEGREDO", ".ssh", "id"), home.write("SEGREDO", ".codex", "auth.json")
	home.write("projeto", "codigo", "a.txt")
	cmd, out := home.command(home.dir, "/usr/bin:/bin", "/bin/sh", "-c",
		"cat "+ssh+" "+codex+"; cat codigo/a.txt; echo ok > codigo/b.txt && echo gravou; touch $HOME/sessao && echo perfil")
	_ = cmd.Run()
	if strings.Contains(out.String(), "SEGREDO") {
		t.Errorf("the workspace exposes credentials:\n%s", out)
	}
	for _, want := range []string{"projeto", "gravou", "perfil"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

// Only the program is reopened. A path in its arguments is data.
func TestBwrapSandboxDoesNotReopenAPathGivenAsArgument(t *testing.T) {
	home := newSandboxHome(t)
	secret := home.write("SEGREDO", ".ssh", "id")
	cmd, out := home.command(physicalTempDir(t), "/usr/bin:/bin", "/bin/cat", secret)
	_ = cmd.Run()
	if strings.Contains(out.String(), "SEGREDO") {
		t.Fatalf("the argument reopened the credential:\n%s", out)
	}
}

// Other programs create and remove sockets all the time, also between the moment
// the mission is prepared and the moment it starts.
func TestBwrapSandboxStartsWhenASocketDisappears(t *testing.T) {
	coverNewSockets(t)
	home := newSandboxHome(t)
	listen := func(parts ...string) (string, net.Listener) {
		path := home.write("", parts...)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		listener, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		return path, listener
	}
	_, alone := listen("a", "x.sock")
	gone, folder := listen("b", "c", "x.sock")
	kept, stays := listen("e", "x.sock")
	defer stays.Close()
	cmd, out := home.command(physicalTempDir(t), "/usr/bin:/bin", "/bin/sh", "-c", "[ -S "+kept+" ] && echo socket; echo ABRIU")
	_ = alone.Close()
	_ = folder.Close()
	if err := os.RemoveAll(filepath.Dir(filepath.Dir(gone))); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err != nil || strings.TrimSpace(out.String()) != "ABRIU" {
		t.Fatalf("the mission must start without the sockets: %v\n%s", err, out)
	}
}

func TestInstallRoot(t *testing.T) {
	hidden := []string{"/h/.config", "/h/data"}
	for program, want := range map[string]string{
		"/h/.config/nvm/v22/bin/node":                     "/h/.config/nvm/v22",
		"/h/.config/yarn/global/node_modules/.bin/claude": "/h/.config/yarn/global/node_modules",
		"/h/.config/bin/tool":                             "/h/.config/bin/tool",
		"/h/data/bin/nexus":                               "/h/data/bin/nexus",
		"/h/data/tool":                                    "/h/data/tool",
	} {
		if got := installRoot(program, hidden); got != want {
			t.Errorf("%s = %s, want %s", program, got, want)
		}
	}
}
