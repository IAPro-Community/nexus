package nexus

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

// Codex brings its own read-only, no-network sandbox for the commands it runs,
// and that sandbox cannot start inside ours.
func TestConsultUsesCodexOwnSandbox(t *testing.T) {
	if got := consultSandboxMode("codex"); got != sandbox.SandboxNone {
		t.Fatalf("codex mode = %q, want none", got)
	}
	if got := consultSandboxMode("opencode"); got != sandbox.SandboxReadOnly {
		t.Fatalf("opencode mode = %q, want read-only", got)
	}
	review := strings.Join(spec.MustGet("codex").ReviewMode, " ")
	if !strings.Contains(review, "--sandbox read-only") {
		t.Fatalf("codex review mode %q no longer enforces read-only", review)
	}
}

func TestConsultArgsKeepCodexInsideItsSandbox(t *testing.T) {
	review := []string{"--sandbox", "read-only", "--ask-for-approval", "never"}
	got := consultArgs("codex", []string{"exec", "pergunta"}, review, "/tmp/x/answer", "")
	// Approval flags are only accepted before the exec subcommand.
	if exec := slices.Index(got, "exec"); exec != len(review) || !slices.Equal(got[:exec], review) {
		t.Fatalf("codex args = %q", got)
	}
	joined := " " + strings.Join(got, " ") + " "
	// Anything that runs outside the command sandbox stays off.
	for _, want := range []string{
		" --ephemeral ", " --ignore-user-config ", " --ignore-rules ", ` -c approval_policy="never" `,
		" --disable apps ", " --disable hooks ", " --disable plugins ",
		" --disable browser_use ", " --disable computer_use ",
		" --output-last-message /tmp/x/answer ",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("codex args %q lack %q", got, want)
		}
	}
	if got[len(got)-1] != "pergunta" || strings.Contains(joined, "openai_base_url") {
		t.Fatalf("codex args = %q", got)
	}
	// A local model gateway comes from the ignored config, so it is passed again.
	got = consultArgs("codex", []string{"exec", "pergunta"}, review, "", "http://127.0.0.1:18080/v1")
	if !slices.Contains(got, `openai_base_url="http://127.0.0.1:18080/v1"`) {
		t.Fatalf("gateway lost: %q", got)
	}
	got = consultArgs("opencode", []string{"run", "pergunta"}, []string{"--x"}, "", "")
	if want := []string{"run", "pergunta", "--x"}; !slices.Equal(got, want) {
		t.Fatalf("other providers args = %q, want %q", got, want)
	}
}

// The CLI prints its banner, the injected instructions and warnings around the
// reply; the person must only see the reply.
func TestConsultAnswerPrefersTheFinalMessageFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "answer")
	if err := os.WriteFile(file, []byte("  só a resposta \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := consultAnswer("codex", "banner\nsó a resposta", file); got != "só a resposta" {
		t.Fatalf("answer = %q", got)
	}
	if got := consultAnswer("codex", "banner", filepath.Join(t.TempDir(), "missing")); got != "" {
		t.Fatalf("missing file = %q, want empty", got)
	}
	if got := consultAnswer("opencode", " resposta direta ", ""); got != "resposta direta" {
		t.Fatalf("providers without a file = %q", got)
	}
}

// Ignoring the user config must not silently send a turn somewhere else.
func TestCodexGatewayComesFromTheIgnoredConfig(t *testing.T) {
	home := t.TempDir()
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if url, err := codexConfigGateway(home); err != nil || url != "" {
		t.Fatalf("no config: %q %v", url, err)
	}
	write("model = \"x\"\nopenai_base_url = \"http://127.0.0.1:18080/v1\"\n[profiles.a]\nmodel_provider = \"ignored\"\n")
	if url, err := codexConfigGateway(home); err != nil || url != "http://127.0.0.1:18080/v1" {
		t.Fatalf("gateway: %q %v", url, err)
	}
	write("model_provider = \"azure\"\n")
	if _, err := codexConfigGateway(home); err == nil {
		t.Fatal("a custom model provider would be dropped silently")
	}
}
