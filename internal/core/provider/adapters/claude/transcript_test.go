package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTranscript(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadTranscriptMeta(t *testing.T) {
	user := func(text string) string {
		return `{"type":"user","cwd":"/work/app","entrypoint":"cli","message":{"role":"user","content":"` + text + `"}}`
	}
	filler := `{"type":"assistant","message":{"content":"` + strings.Repeat("x", 4096) + `"}}`
	long := []string{user("primeiro pedido")}
	for range 200 {
		long = append(long, filler)
	}
	long = append(long, `{"type":"ai-title","aiTitle":"Titulo gerado no fim"}`)

	tests := []struct {
		name       string
		lines      []string
		title      string
		cwd        string
		automation bool
	}{
		{
			name:  "latest generated title wins over first prompt",
			lines: []string{user("corrigir o login"), `{"type":"ai-title","aiTitle":"Antigo"}`, `{"type":"ai-title","aiTitle":"Corrigir login"}`},
			title: "Corrigir login", cwd: "/work/app",
		},
		{
			name:  "user rename wins over generated title",
			lines: []string{user("x"), `{"type":"custom-title","customTitle":"Meu nome"}`, `{"type":"ai-title","aiTitle":"Gerado"}`},
			title: "Meu nome", cwd: "/work/app",
		},
		{
			name: "first real prompt skips commands and meta records",
			lines: []string{
				`{"type":"user","isMeta":true,"message":{"content":"caveat"}}`,
				user("<command-name>/model</command-name>"),
				`{"type":"user","message":{"content":"<local-command-stdout>ok</local-command-stdout>"}}`,
				`{"type":"user","message":{"content":[{"type":"image"},{"type":"text","text":"ajuste   o\nlayout"}]}}`,
			},
			title: "ajuste o layout", cwd: "/work/app",
		},
		{
			name:  "command arguments are a usable prompt",
			lines: []string{user("<command-name>/plan</command-name><command-args>mapear sessoes</command-args>")},
			title: "mapear sessoes", cwd: "/work/app",
		},
		{
			name:  "title written past the head window is read from the tail",
			lines: long,
			title: "Titulo gerado no fim", cwd: "/work/app",
		},
		{
			name:       "sdk runs are automation",
			lines:      []string{`{"type":"user","cwd":"/work/app","entrypoint":"sdk-cli","message":{"content":"Act as Developer"}}`},
			title:      "Act as Developer",
			cwd:        "/work/app",
			automation: true,
		},
		{name: "empty transcript", lines: []string{"{}", "not json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readTranscriptMeta(writeTranscript(t, tt.lines...))
			if got.Title != tt.title || got.CWD != tt.cwd || got.Automation != tt.automation {
				t.Fatalf("meta=%+v, want title=%q cwd=%q automation=%v", got, tt.title, tt.cwd, tt.automation)
			}
		})
	}
}

func TestProjectDirNameMatchesClaudeEncoding(t *testing.T) {
	if got, want := ProjectDirName("/home/dev/.claude/my_app.v2"), "-home-dev--claude-my-app-v2"; got != want {
		t.Fatalf("projectDirName=%q, want %q", got, want)
	}
}
