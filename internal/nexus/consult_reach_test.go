package nexus

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// A question runs in a box without network, unless the CLI is one that can be
// trusted to call its model with read-only tools. The person has to learn who
// cannot answer before sending, not from a failed answer.
func TestOnlyReachableAccountsAnswerQuestions(t *testing.T) {
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENCODE_BASE_URL", "")
	account := func(provider string) ProviderAccount {
		return ProviderAccount{Provider: provider, Profile: "nexus-no-such-profile"}
	}
	claude := account("claude")
	claude.Capabilities = map[string]string{"read_only_review": "UNKNOWN", "headless": "SUPPORTED"}
	var answering []string
	for _, got := range accountsThatAnswerQuestions([]ProviderAccount{claude, account("codex"), account("agy")}) {
		answering = append(answering, got.Provider)
		// Its driver proves no read-only review of its own: the locked box with
		// read tools is what makes a question safe.
		if got.Provider == "claude" && got.Capabilities["read_only_review"] != "SUPPORTED" {
			t.Fatalf("claude cannot be chosen for a question: %v", got.Capabilities)
		}
	}
	// Missions keep what the driver proves: they run without network.
	if claude.Capabilities["read_only_review"] != "UNKNOWN" {
		t.Fatalf("the listed account changed: %v", claude.Capabilities)
	}
	want := []string{"claude", "codex"}
	if !providerSandboxCapable("claude") {
		want = []string{"codex"}
	}
	if !slices.Equal(answering, want) {
		t.Fatalf("answering accounts = %v, want %v", answering, want)
	}
	t.Setenv("OPENCODE_BASE_URL", "http://127.0.0.1:11434/v1")
	if got := accountsThatAnswerQuestions([]ProviderAccount{account("opencode")}); len(got) != 1 {
		t.Fatalf("a model server on this computer is reachable: %+v", got)
	}
	// A server on the network is not, whatever its port.
	t.Setenv("OPENCODE_BASE_URL", "http://models.example:11434/v1")
	if got := accountsThatAnswerQuestions([]ProviderAccount{account("opencode")}); len(got) != 0 {
		t.Fatalf("a remote server is not reachable: %+v", got)
	}
}

// Claude's plan mode alone still runs hooks and MCP servers of the project: a
// question gets read tools only and none of the project's configuration.
func TestClaudeQuestionsGetReadToolsOnly(t *testing.T) {
	got := consultArgs("claude", []string{"-p", "why?"}, []string{"--permission-mode", "plan"}, "", "")
	want := []string{"-p", "why?", "--safe-mode", "--strict-mcp-config", "--tools", "Read,Grep,Glob",
		"--permission-mode", "dontAsk", "--setting-sources", "user", "--no-session-persistence", "--output-format", "stream-json", "--verbose", "--include-partial-messages"}
	if !slices.Equal(got, want) {
		t.Fatalf("claude consult args = %q", got)
	}
}

// "exit status 8" tells the person nothing: the last words of the CLI do.
func TestConsultFailureSaysWhatTheCLISaid(t *testing.T) {
	err := consultFailure("claude", errors.New("contained provider run: exit status 8"),
		"starting\n\nAPI Error: 529 overloaded\nAuthorization: Bearer abcdefghijklmnopqrstuvwxyz0123456789\n")
	if !strings.Contains(err.Error(), "529 overloaded") || strings.Contains(err.Error(), "abcdefghij") {
		t.Fatalf("error = %v", err)
	}
	long := consultFailure("codex", errors.New("exit status 1"), strings.Repeat("ç", 5000))
	if len(long.Error()) > 900 || !utf8.ValidString(long.Error()) {
		t.Fatalf("too long or broken: %d", len(long.Error()))
	}
	if got := consultFailure("codex", errors.New("exit status 1"), " \n"); got.Error() != "exit status 1" {
		t.Fatalf("nothing was said: %v", got)
	}
}

// Changing files from the chat runs confined and without network. Only a CLI
// with a sandbox of its own, or one pointed at a model on this computer, can do
// that; the others have to be refused before sending, not after.
func TestOnlyConfinedAccountsChangeFilesFromTheChat(t *testing.T) {
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENCODE_BASE_URL", "")
	account := func(provider string) ProviderAccount {
		return ProviderAccount{Provider: provider, Profile: "nexus-no-such-profile"}
	}
	var writing []string
	for _, got := range accountsThatChangeFiles([]ProviderAccount{account("claude"), account("codex"), account("opencode"), account("agy")}) {
		writing = append(writing, got.Provider)
	}
	if !slices.Equal(writing, []string{"codex"}) {
		t.Fatalf("writing accounts = %v, want codex only", writing)
	}
	t.Setenv("OPENCODE_BASE_URL", "http://127.0.0.1:11434/v1")
	local := accountsThatChangeFiles([]ProviderAccount{account("opencode")})
	if providerSandboxCapable("opencode") != (len(local) == 1) {
		t.Fatalf("a model server on this computer is reachable: %+v", local)
	}
	// No refusal may send the person to a way that fails as well.
	if text := errNoAnswerInSafeMode("agy").Error(); strings.Contains(text, "autonomous") {
		t.Fatalf("suggests a mode that refuses it too: %s", text)
	}
}
