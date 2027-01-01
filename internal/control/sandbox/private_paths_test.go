package sandbox

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// shortHome is a folder outside /tmp, which the sandbox always hides, with a
// path short enough for a socket (about 100 bytes).
func shortHome(t *testing.T) string {
	t.Helper()
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(here, ".nx-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// coverNewSockets is for the sockets that a test has just created.
func coverNewSockets(t *testing.T) {
	t.Helper()
	age := newSocketAge
	newSocketAge = 0
	t.Cleanup(func() { newSocketAge = age })
}

// A mission must not reach what would let it leave the sandbox.
func TestBwrapSandboxHidesSocketsCredentialsAndOtherAccounts(t *testing.T) {
	if runtime.GOOS != "linux" || !SandboxAvailable(SandboxReadOnly) {
		t.Skip("bwrap not available on this host")
	}
	coverNewSockets(t)
	home := shortHome(t)
	dataDir := filepath.Join(home, "d")
	t.Setenv("NEXUS_REAL_HOME", home)
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("NEXUS_STATE_DIR", filepath.Join(home, ".local", "state", "nexus"))
	t.Setenv("NEXUS_CONFIG_DIR", filepath.Join(home, ".config", "nexus"))
	write := func(parts ...string) string {
		path := filepath.Join(append([]string{home}, parts...)...)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("SEGREDO"), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	profileHome := filepath.Join(dataDir, "p", "home")
	secrets := []string{
		write(".ssh", "id_ed25519"), write(".codex", "auth.json"), write(".npmrc"),
		write(".config", "gh", "hosts.yml"), write("d", "nexus.db"),
		write("d", "profiles", "codex", "outra", "home", ".codex", "auth.json"),
	}
	visible := []string{
		write("d", "p", "home", ".codex", "auth.json"),
		write(".codex", "sessions", "conversa.jsonl"), write(".nvm", "versions", "ferramenta"),
	}
	// A program managed by Nexus lives in the hidden folder and must still run.
	program := filepath.Join(dataDir, "runtime", "bin", "ferramenta")
	if err := os.MkdirAll(filepath.Dir(program), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/bin/sh", program); err != nil {
		t.Fatal(err)
	}
	var sockets []string
	for _, name := range []string{".daemon.sock", filepath.Join("d", "p", "home", "c.sock")} {
		listener, err := net.Listen("unix", filepath.Join(home, name))
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		sockets = append(sockets, filepath.Join(home, name))
	}
	workspace := physicalTempDir(t)

	var script strings.Builder
	for _, path := range append(append([]string{}, secrets...), visible...) {
		script.WriteString("grep -q SEGREDO '" + path + "' 2>/dev/null && echo 'le " + path + "'\n")
	}
	for _, path := range append(sockets, "/run/docker.sock", "/run/dbus/system_bus_socket") {
		script.WriteString("[ -S '" + path + "' ] && echo 'socket " + path + "'\n")
	}
	script.WriteString("cat '" + filepath.Join(home, ".npmrc") + "' && echo 'npmrc abre'\n")
	script.WriteString("touch '" + profileHome + "/sessao' && echo 'perfil grava'\n")
	script.WriteString("ls -d /proc/[0-9]* | wc -l | sed 's/^/processos=/'\n")
	env := []string{"HOME=" + profileHome, "PATH=" + os.Getenv("PATH")}
	spec, args, wrapped, err := BuildSandbox(SandboxWorkspaceWrite, workspace, program, []string{"-c", script.String()}, env)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = wrapped
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sandbox failed: %v\n%s", err, raw)
	}
	out := string(raw)
	for _, path := range secrets {
		if strings.Contains(out, "le "+path) {
			t.Errorf("the sandbox can read %s", path)
		}
	}
	if strings.Contains(out, "socket ") {
		t.Errorf("the sandbox sees host sockets:\n%s", out)
	}
	for _, path := range visible {
		if !strings.Contains(out, "le "+path) {
			t.Errorf("the provider lost access to %s", path)
		}
	}
	for _, want := range []string{"npmrc abre", "perfil grava"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if _, count, ok := strings.Cut(out, "processos="); !ok || len(strings.TrimSpace(count)) > 1 {
		t.Errorf("the sandbox sees processes of the host: %s", out)
	}
}

func TestListeningSocketPath(t *testing.T) {
	for line, want := range map[string]string{
		"0000000000000000: 00000002 00000000 00010000 0001 01 123 /home/a b/x.sock": "/home/a b/x.sock",
		"0000000000000000: 00000003 00000000 00000000 0001 03 124 /home/a/x.sock":   "",
		"0000000000000000: 00000002 00000000 00010000 0001 01 125 @abstract":        "",
		"Num       RefCount Protocol Flags    Type St Inode Path":                   "",
	} {
		if got := listeningSocketPath(line); got != want {
			t.Errorf("%q = %q, want %q", line, got, want)
		}
	}
}
