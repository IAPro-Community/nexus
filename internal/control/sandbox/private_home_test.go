package sandbox

import (
	"bytes"
	"errors"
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

// listen opens a socket where another program would accept connections.
func (h *sandboxHome) listen(parts ...string) (string, net.Listener) {
	h.t.Helper()
	path := h.write("", parts...)
	if err := os.Remove(path); err != nil {
		h.t.Fatal(err)
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = listener.Close() })
	return path, listener
}

// seen runs a script in the sandbox and returns what it printed.
func (h *sandboxHome) seen(workspace, script string) string {
	h.t.Helper()
	cmd, out := h.command(workspace, "/usr/bin:/bin", "/bin/sh", "-c", script)
	if err := cmd.Run(); err != nil {
		h.t.Fatalf("the mission did not start: %v\n%s", err, out)
	}
	return out.String()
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
	_, alone := home.listen("a", "x.sock")
	gone, folder := home.listen("b", "c", "x.sock")
	kept, _ := home.listen("e", "x.sock")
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

// The folder is mounted again without its credential, which must not bring back a
// socket that is deeper in it.
func TestBwrapSandboxHidesASocketBelowTheFolderOfAProvider(t *testing.T) {
	coverNewSockets(t)
	home := newSandboxHome(t)
	home.write("x", ".codex", "auth.json")
	log := home.write("registro", ".codex", "control", "log.txt")
	path, _ := home.listen(".codex", "control", "a.sock")
	alone, _ := home.listen(".codex", "daemon", "b.sock")
	out := home.seen(physicalTempDir(t), "for s in "+path+" "+alone+"; do [ -S $s ] && echo socket; done; cat "+log)
	if out != "registro" {
		t.Fatalf("the sockets must be hidden and the rest of the folder visible:\n%s", out)
	}
}

// A socket that has just been created may disappear at any moment, so its folder
// is mounted without it: the mission starts either way and never reaches it.
func TestBwrapSandboxHidesASocketThatHasJustBeenCreated(t *testing.T) {
	home := newSandboxHome(t)
	note := home.write("nota", ".omp", "run", "nota.txt")
	age := newFileAge
	newFileAge = time.Second
	t.Cleanup(func() { newFileAge = age })
	time.Sleep(1100 * time.Millisecond)
	stays, _ := home.listen(".omp", "run", "a.sock")
	deep, _ := home.listen(".omp", "run", "new", "b.sock")
	_, goes := home.listen(".omp", "run", "c.sock")
	gone, closed := home.listen(".omp", "run", "other", "d.sock")
	script := "for s in " + stays + " " + deep + "; do [ -S $s ] && echo socket; done; cat " + note
	cmd, out := home.command(physicalTempDir(t), "/usr/bin:/bin", "/bin/sh", "-c", script)
	_, _ = goes.Close(), closed.Close()
	if err := os.RemoveAll(filepath.Dir(gone)); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err != nil || out.String() != "nota" {
		t.Fatalf("the mission must start without the sockets: %v\n%s", err, out)
	}
}

// Mounting a folder without its new socket must not bring back the old ones that
// are deeper in it.
func TestBwrapSandboxHidesOldSocketsBesideANewOne(t *testing.T) {
	home := newSandboxHome(t)
	age := newFileAge
	newFileAge = time.Second
	t.Cleanup(func() { newFileAge = age })
	note := home.write("nota", ".omp", "run", "daemon", "nota.txt")
	old, _ := home.listen(".omp", "run", "daemon", "old.sock")
	alone, _ := home.listen(".omp", "run", "other", "old.sock")
	time.Sleep(1100 * time.Millisecond)
	recent, _ := home.listen(".omp", "run", "new.sock")
	out := home.seen(physicalTempDir(t), "for s in "+old+" "+alone+" "+recent+"; do [ -S $s ] && echo socket; done; cat "+note)
	if out != "nota" {
		t.Fatalf("a socket is visible or the folder is not:\n%s", out)
	}
}

func TestBwrapSandboxHidesTheCredentialsOfAProviderFolderUsedAsWorkspace(t *testing.T) {
	coverNewSockets(t)
	home := newSandboxHome(t)
	for _, name := range []string{".credentials.json", ".credentials.json.bak"} {
		home.write("SEGREDO", ".claude", name)
	}
	for _, name := range []string{"auth.json", "auth.json.bak"} {
		home.write("SEGREDO", ".codex", name)
	}
	home.write("roteiro", ".claude", "commands", "a.md")
	out := home.seen(filepath.Join(home.dir, ".claude"), "cat .credentials.json* ../.codex/auth.json* commands/a.md; echo x > commands/b.md && echo gravou")
	if strings.Contains(out, "SEGREDO") || !strings.Contains(out, "roteiro") || !strings.Contains(out, "gravou") {
		t.Fatalf("the credential must stay hidden and the workspace writable:\n%s", out)
	}
}

// Programs leave copies of a credential beside it and in folders of their own.
func TestBwrapSandboxHidesTheCopiesOfACredential(t *testing.T) {
	coverNewSockets(t)
	home := newSandboxHome(t)
	secrets := []string{
		home.write("SEGREDO", ".claude", "backups", ".claude.json.backup.1"),
		home.write("SEGREDO", ".claude.json.backup.2"), home.write("SEGREDO", ".npmrc.bak"),
	}
	home.write("x", ".npmrc.d", "a")
	home.write("conversa", ".claude", "projects", "a.jsonl")
	script := "cat " + strings.Join(secrets, " ") + "; cat " + home.dir + "/.claude/projects/a.jsonl"
	for _, workspace := range []string{physicalTempDir(t), home.dir} {
		if out := home.seen(workspace, script); strings.Contains(out, "SEGREDO") || !strings.Contains(out, "conversa") {
			t.Errorf("%s: a copy is visible or the history is not:\n%s", workspace, out)
		}
	}
}

// People keep the folder of a provider in a repository of settings.
func TestBwrapSandboxHidesCredentialsLinkedIntoTheWorkspace(t *testing.T) {
	home := newSandboxHome(t)
	secret := home.write("SEGREDO", "dotfiles", "claude", ".credentials.json")
	file := home.write("SEGREDO", "dotfiles", "codex.json")
	home.write("x", ".codex", "x")
	for link, target := range map[string]string{".claude": filepath.Dir(secret), ".codex/auth.json": file} {
		if err := os.Symlink(target, filepath.Join(home.dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	out := home.seen(filepath.Join(home.dir, "dotfiles"), "cat "+secret+" "+file+"; echo x > claude/novo && echo gravou")
	if strings.Contains(out, "SEGREDO") || !strings.Contains(out, "gravou") {
		t.Fatalf("the credential must stay hidden and the workspace writable:\n%s", out)
	}
}

// The folder of an old socket may also disappear while the mission opens.
func TestBwrapSandboxStartsWhenTheFolderOfAnOldSocketDisappears(t *testing.T) {
	home := newSandboxHome(t)
	age := newFileAge
	newFileAge = time.Second
	t.Cleanup(func() { newFileAge = age })
	home.write("", ".omp", "run", "x", "nota")
	old, listener := home.listen(".omp", "run", "x", "s", "o.sock") // socket paths are limited to 108 bytes
	time.Sleep(1100 * time.Millisecond)
	home.listen(".omp", "run", "new.sock")
	cmd, out := home.command(physicalTempDir(t), "/usr/bin:/bin", "/bin/sh", "-c", "echo ABRIU")
	_ = listener.Close()
	if err := os.RemoveAll(filepath.Dir(old)); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err != nil || out.String() != "ABRIU\n" {
		t.Fatalf("the mission must start: %v\n%s", err, out)
	}
}

// Another account may hold the program, never what else is in its home.
func TestBwrapSandboxDoesNotReopenTheHomeOfAnotherAccount(t *testing.T) {
	home := newSandboxHome(t)
	other := []string{"d", "profiles", "claude", "other", "home"}
	in := func(content string, parts ...string) string {
		return home.write(content, append(append([]string{}, other...), parts...)...)
	}
	secret := in("SEGREDO", ".local", "share", "opencode", "auth.json")
	for _, program := range []string{in("#!/bin/sh\necho ABRIU; cat "+secret+"\n", ".local", "bin", "ia"), in("#!/bin/sh\necho ABRIU; cat "+secret+"\n", "bin", "ia")} {
		cmd, out := home.command(physicalTempDir(t), "/usr/bin:/bin", program)
		_ = cmd.Run()
		if !strings.Contains(out.String(), "ABRIU") || strings.Contains(out.String(), "SEGREDO") {
			t.Fatalf("%s must run without the rest of the home:\n%s", program, out)
		}
	}
}

func TestBwrapSandboxStartsAPythonProgramAndAPackageWithItsOwnSettings(t *testing.T) {
	home := newSandboxHome(t)
	home.write("", "d", "tools", ".venv", "pyvenv.cfg")
	python := home.write("#!/bin/sh\necho ABRIU\n", "d", "tools", ".venv", "bin", "python")
	library := home.write("echo ABRIU\n", "d", "package", "lib", "x.sh")
	home.write("", "d", "package", ".npmrc")
	for _, program := range []string{
		home.write("#!/usr/bin/env -S "+python+"\n", "d", "tools", ".venv", "bin", "ia"),
		home.write("#!/bin/sh\n. "+library+"\n", "d", "package", "bin", "ia"),
	} {
		cmd, out := home.command(physicalTempDir(t), "/usr/bin:/bin", program)
		if err := cmd.Run(); err != nil || out.String() != "ABRIU\n" {
			t.Errorf("%s did not run: %v\n%s", program, err, out)
		}
	}
}

func TestInstallRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("only the Linux sandbox uses these paths")
	}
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

// bwrap creates what it covers, so a socket that disappears meanwhile would leave
// an empty file that its program cannot open again.
func TestBwrapSandboxLeavesNothingWhereASocketDisappeared(t *testing.T) {
	home := newSandboxHome(t)
	workspace := filepath.Join(home.dir, "p")
	path, listener := home.listen("p", "a.sock")
	kept := home.write("", "p", "vazio")
	spec, args, env, err := BuildSandbox(SandboxWorkspaceWrite, workspace, "/bin/true", nil, []string{"HOME=" + t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	_ = listener.Close()
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("bwrap no longer creates the mount point, so the cleanup can go: %v", err)
	}
	// The agent may leave a link in place of the folder.
	moved := filepath.Join(home.dir, "fora")
	if err := errors.Join(os.Rename(workspace, moved), os.Symlink(moved, workspace)); err != nil {
		t.Fatal(err)
	}
	spec.Cleanup()
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("the cleanup went through a link: %v", err)
	}
	if err := errors.Join(os.Remove(workspace), os.Rename(moved, workspace)); err != nil {
		t.Fatal(err)
	}
	spec.Cleanup()
	again, err := net.Listen("unix", path)
	if err != nil {
		t.Fatalf("the program cannot open its socket again: %v", err)
	}
	spec.Cleanup()
	_, socketErr := os.Lstat(path)
	_ = again.Close()
	if _, err := os.Stat(kept); err != nil || socketErr != nil {
		t.Fatalf("the cleanup removed something else: %v, %v", err, socketErr)
	}
}

func TestBwrapSandboxHasItsOwnTemporaryFolder(t *testing.T) {
	newSandboxHome(t)
	elsewhere := t.TempDir()
	for _, mode := range []SandboxMode{SandboxReadOnly, SandboxReadOnlyOnline, SandboxWorkspaceWrite} {
		spec, args, env, err := BuildSandbox(mode, t.TempDir(), "/bin/sh", []string{"-c", "mktemp && echo $TMPDIR$TMP$TEMP"},
			[]string{"HOME=" + t.TempDir(), "PATH=/usr/bin:/bin", "TMPDIR=" + elsewhere, "TMP=" + elsewhere, "TEMP=" + elsewhere})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(spec.Binary, args...)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil || !strings.HasSuffix(string(out), "/tmp/tmp/tmp\n") {
			t.Errorf("%s: %v\n%s", mode, err, out)
		}
	}
}

// In a read-only workspace bwrap cannot create the mount point and gives up
// before the command: that is the one failure after which opening again is safe.
func TestBwrapSandboxSaysWhenItLostWhatItWouldCover(t *testing.T) {
	home := newSandboxHome(t)
	_, listener := home.listen("p", "a.sock")
	var spec *SandboxSpec
	open := func(closeFirst bool) (string, error) {
		opened, args, env, err := BuildSandbox(SandboxReadOnlyOnline, filepath.Join(home.dir, "p"), "/bin/echo", []string{"abriu"}, []string{"HOME=" + t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		spec = opened
		if closeFirst {
			_ = listener.Close()
		}
		cmd := exec.Command(spec.Binary, args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	path := filepath.Join(home.dir, "p", "a.sock")
	if out, err := open(true); err == nil || !spec.LostMountPoint(out) {
		t.Fatalf("lost mount point not recognized: %v %q", err, out)
	}
	lost := "bwrap: Can't create file at " + path + ": Read-only file system"
	for _, out := range []string{"", "bwrap: execvp x: No such file or directory", "bwrap: Can't create file at /x: y", lost + "\nanswer", "I saw " + lost} {
		if spec.LostMountPoint(out) {
			t.Errorf("%q would run the command twice", out)
		}
	}
	if out, err := open(false); err != nil || out != "abriu\n" {
		t.Fatalf("the second opening: %v %q", err, out)
	}
}

// People keep projects behind a link, as in ~/projects, and so may be the profile.
func TestBwrapSandboxOpensAWorkspaceBehindALink(t *testing.T) {
	home := newSandboxHome(t)
	home.write("conteudo", "disco", "p", "a")
	secret := home.write("SEGREDO", ".codex", "auth.json")
	home.write("perfil", "disco", "perfil", "b")
	link := filepath.Join(home.dir, "projetos")
	if err := os.Symlink(filepath.Join(home.dir, "disco"), link); err != nil {
		t.Fatal(err)
	}
	script := "cat a " + link + "/p/a $HOME/b; cat " + secret + "; echo x > novo && echo x > $HOME/novo && echo gravou"
	spec, args, env, err := BuildSandbox(SandboxWorkspaceWrite, link+"/p", "/bin/sh", []string{"-c", script}, []string{"HOME=" + link + "/perfil", "PATH=/usr/bin:/bin"})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "conteudoconteudoperfil") || !strings.Contains(string(out), "gravou") || strings.Contains(string(out), "SEGREDO") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// The link may be in a folder that the sandbox shows empty.
func TestBwrapSandboxKeepsALinkThatWouldBeHidden(t *testing.T) {
	home := newSandboxHome(t)
	home.write("projeto", "p", "a")
	home.write("perfil", "perfil", "b")
	hidden := filepath.Dir(home.write("x", ".ssh", "id"))
	temporary, err := os.MkdirTemp("/tmp", "nx-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(temporary) })
	workspace, profile := filepath.Join(temporary, "projeto"), filepath.Join(hidden, "perfil")
	if err := errors.Join(os.Symlink(filepath.Join(home.dir, "p"), workspace), os.Symlink(filepath.Join(home.dir, "perfil"), profile)); err != nil {
		t.Fatal(err)
	}
	spec, args, env, err := BuildSandbox(SandboxWorkspaceWrite, workspace, "/bin/sh",
		[]string{"-c", "cat " + workspace + "/a $HOME/b && echo x > " + workspace + "/novo && ls " + hidden}, []string{"HOME=" + profile, "PATH=/usr/bin:/bin"})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(spec.Binary, args...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "projetoperfilperfil\n" {
		t.Fatalf("%v\n%s", err, out)
	}
}
