package toolimport

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeHerdr(t *testing.T, home, body string) {
	t.Helper()
	file := filepath.Join(home, ".local", "state", "herdr-core", "default", "docs.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func herdrSpaces(spaces ...map[string]any) string {
	raw, _ := json.Marshal(map[string]any{"herdr-app": map[string]any{"version": 526, "value": map[string]any{"spaces": spaces}}})
	return string(raw)
}

type document struct {
	domain, payload string
	version         int
}

func orcaFile(home, folder string) string {
	return filepath.Join(home, ".config", folder, "profiles", "local-default", "profile-state.db")
}

// writeOrca leaves the connection open: the caller decides when Orca "closes".
func writeOrca(t *testing.T, home, folder string, docs ...document) *sql.DB {
	t.Helper()
	file := orcaFile(home, folder)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	for _, query := range []string{
		"PRAGMA journal_mode=WAL", "PRAGMA wal_autocheckpoint=0",
		"CREATE TABLE IF NOT EXISTS profile_state_documents (domain TEXT, payload TEXT, domain_version INTEGER)",
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range docs {
		if _, err := db.Exec("INSERT INTO profile_state_documents VALUES (?,?,?)", d.domain, d.payload, d.version); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func only(t *testing.T, home string, tool Tool) Source {
	t.Helper()
	sources := Read(context.Background(), home)
	if len(sources) != 1 || sources[0].Tool != tool {
		t.Fatalf("sources = %+v, want only %s", sources, tool)
	}
	return sources[0]
}

func wantFolders(t *testing.T, got Source, want ...Folder) {
	t.Helper()
	if got.Status != Ready || fmt.Sprint(got.Folders) != fmt.Sprint(want) {
		t.Fatalf("got %s %v, want ready %v", got.Status, got.Folders, want)
	}
}

func TestReadNothingInstalled(t *testing.T) {
	if got := Read(context.Background(), t.TempDir()); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestReadHerdrSpaces(t *testing.T) {
	home := t.TempDir()
	writeHerdr(t, home, herdrSpaces(
		map[string]any{"id": "a", "name": "Loja", "folder": "/p/loja", "tabs": []any{}},
		map[string]any{"id": "b", "name": "Outra aba", "folder": "/p/loja/"},
		map[string]any{"id": "c", "name": "", "folder": "/p/api"},
	))
	wantFolders(t, only(t, home, Herdr), Folder{Name: "Loja", Path: "/p/loja"}, Folder{Name: "api", Path: "/p/api"})
}

func TestReadOrcaReposAndFolders(t *testing.T) {
	home := t.TempDir()
	_ = writeOrca(t, home, "orca",
		document{"repos", `[{"id":"1","path":"/p/loja","displayName":"Loja","kind":"git"},{"path":"/srv/x","displayName":"Longe","connectionId":"ssh-1"}]`, 1}).Close()
	_ = writeOrca(t, home, "orca-mobile",
		document{"repos", `[{"path":"/p/loja","displayName":"Repetida"}]`, 1},
		document{"folderWorkspaces", `[{"name":"Notas","folderPath":"/p/notas","connectionId":null},{"name":"Velha","folderPath":"/p/velha","isArchived":true}]`, 1}).Close()
	wantFolders(t, only(t, home, Orca),
		Folder{Name: "Loja", Path: "/p/loja"}, Folder{Name: "Longe", Path: "/srv/x", Remote: true}, Folder{Name: "Notas", Path: "/p/notas"})
}

func TestReadOrcaNeverTouchesOtherDomains(t *testing.T) {
	home := t.TempDir()
	_ = writeOrca(t, home, "orca",
		document{"settings", `{"token":"SEGREDO-FALSO"`, 99},
		document{"repos", `[{"path":"/p/loja","displayName":"Loja","authToken":"SEGREDO-FALSO"}]`, 1}).Close()
	got := Read(context.Background(), home)
	if len(got) != 1 || got[0].Status != Ready || strings.Contains(fmt.Sprintf("%+v", got), "SEGREDO-FALSO") {
		t.Fatalf("got %+v", got)
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = fmt.Sprint(info.ModTime().UnixNano(), info.Size(), string(raw))
	}
	return files
}

// openOrca keeps the database open in another process, as Orca does: inside one
// process SQLite would share the memory of the writer with the reader.
func openOrca(t *testing.T, home string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestOrcaProcess$")
	cmd.Env = append(os.Environ(), "TOOLIMPORT_ORCA_HOME="+home)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stdin.Close(); _ = cmd.Wait() })
	if line, err := bufio.NewReader(stdout).ReadString('\n'); err != nil || line != "open\n" {
		t.Fatalf("the other process said %q: %v", line, err)
	}
}

func TestOrcaProcess(t *testing.T) {
	home := os.Getenv("TOOLIMPORT_ORCA_HOME")
	if home == "" {
		t.Skip("only runs as the other process")
	}
	writeOrca(t, home, "orca", document{"repos", `[{"path":"/p/loja","displayName":"Loja"}]`, 1})
	fmt.Println("open")
	_, _ = io.Copy(io.Discard, os.Stdin)
}

func TestReadOrcaLeavesItsFolderAlone(t *testing.T) {
	for _, open := range []bool{false, true} {
		t.Run(fmt.Sprintf("orca open %v", open), func(t *testing.T) {
			home := t.TempDir()
			if open {
				openOrca(t, home)
			} else {
				_ = writeOrca(t, home, "orca", document{"repos", `[{"path":"/p/loja","displayName":"Loja"}]`, 1}).Close()
			}
			dir := filepath.Dir(orcaFile(home, "orca"))
			before := snapshot(t, dir)
			if _, wal := before["profile-state.db-wal"]; wal != open {
				t.Fatalf("fixture: wal present = %v", wal)
			}
			// The row exists only in the -wal while Orca is open.
			wantFolders(t, only(t, home, Orca), Folder{Name: "Loja", Path: "/p/loja"})
			if after := snapshot(t, dir); fmt.Sprint(after) != fmt.Sprint(before) {
				t.Fatal("reading changed the folder of Orca")
			}
		})
	}
}

func TestReadOrcaAsksToOpenOnce(t *testing.T) {
	source, home := t.TempDir(), t.TempDir()
	writeOrca(t, source, "orca", document{"repos", `[{"path":"/p/loja"}]`, 1})
	for _, suffix := range []string{"", "-wal"} {
		raw, err := os.ReadFile(orcaFile(source, "orca") + suffix)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(orcaFile(home, "orca")), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(orcaFile(home, "orca")+suffix, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := only(t, home, Orca)
	if got.Status != OpenOnce || len(got.Folders) != 0 {
		t.Fatalf("got %+v", got)
	}
	if names := snapshot(t, filepath.Dir(orcaFile(home, "orca"))); len(names) != 2 {
		t.Fatalf("files were created: %d", len(names))
	}
}

func TestReadRejectsUnknownFormats(t *testing.T) {
	good := `[{"path":"/p/loja"}]`
	for name, c := range map[string]struct {
		tool  Tool
		write func(t *testing.T, home string)
	}{
		"herdr cut":       {Herdr, func(t *testing.T, home string) { writeHerdr(t, home, herdrSpaces()[:20]) }},
		"herdr no spaces": {Herdr, func(t *testing.T, home string) { writeHerdr(t, home, `{"herdr-app":{"value":{}}}`) }},
		"herdr not a list": {Herdr, func(t *testing.T, home string) {
			writeHerdr(t, home, `{"herdr-app":{"value":{"spaces":{"a":1}}}}`)
		}},
		"herdr too large": {Herdr, func(t *testing.T, home string) {
			writeHerdr(t, home, herdrSpaces(map[string]any{"folder": "/p/a", "name": strings.Repeat("x", maxDocument)}))
		}},
		"herdr link outside": {Herdr, func(t *testing.T, home string) {
			writeHerdr(t, home, "")
			file := filepath.Join(home, ".local", "state", "herdr-core", "default", "docs.json")
			outside := filepath.Join(t.TempDir(), "other.json")
			if err := os.WriteFile(outside, []byte(herdrSpaces(map[string]any{"folder": "/p/a"})), 0o600); err != nil {
				t.Fatal(err)
			}
			_ = os.Remove(file)
			if err := os.Symlink(outside, file); err != nil {
				t.Skip("links are not available")
			}
		}},
		"orca not a database": {Orca, func(t *testing.T, home string) {
			_ = writeOrca(t, home, "orca").Close()
			if err := os.WriteFile(orcaFile(home, "orca"), []byte("texto qualquer, nada de banco"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		"orca other table": {Orca, func(t *testing.T, home string) {
			db := writeOrca(t, home, "orca")
			if _, err := db.Exec("DROP TABLE profile_state_documents"); err != nil {
				t.Fatal(err)
			}
			_ = db.Close()
		}},
		"orca without repos": {Orca, func(t *testing.T, home string) { _ = writeOrca(t, home, "orca").Close() }},
		"orca newer version": {Orca, func(t *testing.T, home string) {
			_ = writeOrca(t, home, "orca", document{"repos", good, 2}).Close()
		}},
		"orca one bad profile": {Orca, func(t *testing.T, home string) {
			_ = writeOrca(t, home, "orca", document{"repos", good, 1}).Close()
			_ = writeOrca(t, home, "orca-mobile", document{"repos", `{}`, 1}).Close()
		}},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			c.write(t, home)
			if got := only(t, home, c.tool); got.Status != Unsupported || len(got.Folders) != 0 {
				t.Fatalf("got %s with %d folders", got.Status, len(got.Folders))
			}
		})
	}
}

func TestReadLimitsNames(t *testing.T) {
	home := t.TempDir()
	spaces := []map[string]any{
		{"name": strings.Repeat("é", 5000), "folder": "/p/longa"},
		{"name": "a\x1b[31mb\nc", "folder": "/p/escapes"},
		{"name": "relativa", "folder": "p/relativa"},
		{"name": "nula", "folder": "/p/\x00nula"},
	}
	for i := range 600 {
		spaces = append(spaces, map[string]any{"name": "n", "folder": fmt.Sprintf("/p/%d", i)})
	}
	writeHerdr(t, home, herdrSpaces(spaces...))
	got := only(t, home, Herdr)
	if got.Status != Ready || len(got.Folders) != maxFolders {
		t.Fatalf("got %s with %d folders", got.Status, len(got.Folders))
	}
	if n := len([]rune(got.Folders[0].Name)); n != maxName {
		t.Fatalf("name has %d letters", n)
	}
	if got.Folders[1].Name != "a[31mbc" || got.Folders[2].Path != "/p/0" {
		t.Fatalf("got %+v", got.Folders[1:3])
	}
}

func TestMain(m *testing.M) {
	if runtime.GOOS == "windows" {
		fmt.Println("skipped: the tools keep these files only on Linux and macOS")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestReadOrcaKeepsAFolderThatIsAlsoInAnotherMachine(t *testing.T) {
	home := t.TempDir()
	_ = writeOrca(t, home, "orca", document{"repos",
		`[{"path":"/p/loja","displayName":"Longe","connectionId":"ssh-1"},{"path":"/p/loja","displayName":"Loja"}]`, 1}).Close()
	wantFolders(t, only(t, home, Orca),
		Folder{Name: "Longe", Path: "/p/loja", Remote: true}, Folder{Name: "Loja", Path: "/p/loja"})
}
