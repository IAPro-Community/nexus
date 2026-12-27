package nexus

import (
	"reflect"
	"strings"
	"testing"
)

func TestAttachmentsReachEachCLIInItsOwnWay(t *testing.T) {
	files := []SingleTurnAttachment{
		{Name: "tela.png", Kind: "image", Path: "/d/att_1.png"},
		{Name: "notas.md", Kind: "text", Path: "/d/att_2.md"},
		{Name: "recado.ogg", Kind: "audio", Path: "/d/att_3.ogg"},
	}
	for provider, want := range map[string][]string{
		"claude":   {"--add-dir=/d"},
		"agy":      {"--add-dir=/d"},
		"codex":    {"--image=/d/att_1.png"},
		"opencode": {"--file=/d/att_1.png", "--file=/d/att_2.md"},
		"other":    nil,
	} {
		if got := attachmentArgs(provider, "/d", files); !reflect.DeepEqual(got, want) {
			t.Errorf("%s args = %v, want %v", provider, got, want)
		}
	}
	if got := attachmentArgs("claude", "", nil); got != nil {
		t.Errorf("a conversation without files got %v", got)
	}
}

func TestPromptNamesFilesAndNeverPretendsToHaveHeardAudio(t *testing.T) {
	prompt := promptWithAttachments("Resuma", []SingleTurnAttachment{
		{Name: "tela.png", Kind: "image", Path: "/d/att_1.png"},
		{Name: "mudo.ogg", Kind: "audio", Path: "/d/att_2.ogg"},
		{Name: "dito.ogg", Kind: "audio", Path: "/d/att_3.ogg", Transcript: "liga amanhã", Transcriber: "Groq"},
	})
	for _, want := range []string{"Resuma", `"tela.png": /d/att_1.png`, "Sem transcrição", `Transcrição automática (Groq): "liga amanhã"`} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, prompt)
		}
	}
	if promptWithAttachments("Resuma", nil) != "Resuma" {
		t.Error("a message without files changed")
	}
}
