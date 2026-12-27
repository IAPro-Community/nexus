package nexus

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// attachmentTranscriptMaxRunes keeps the prompt within the argument size an
// operating system accepts. The whole transcript stays in the conversation.
const attachmentTranscriptMaxRunes = 12_000

// SingleTurnAttachment is a file the person sent with the message.
type SingleTurnAttachment struct {
	Name        string
	Kind        string
	Path        string
	Transcript  string
	Transcriber string
}

// RenderSingleTurnAttachments tells the agent which files came with a message
// and what can be done with each. An audio file without a transcript is said
// to be one, so the agent does not pretend to have heard it.
func RenderSingleTurnAttachments(files []SingleTurnAttachment) string {
	if len(files) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("Arquivos enviados pela pessoa com esta mensagem (somente leitura). Abra os que forem necessários para responder:")
	for _, file := range files {
		fmt.Fprintf(&out, "\n- %s %q: %s", attachmentKindLabel(file.Kind), file.Name, file.Path)
		if file.Kind != store.WorkspaceChatAttachmentAudio {
			continue
		}
		if strings.TrimSpace(file.Transcript) == "" {
			out.WriteString("\n  Sem transcrição: o conteúdo falado não está disponível. Diga isso se a resposta depender dele.")
			continue
		}
		transcript := file.Transcript
		if utf8.RuneCountInString(transcript) > attachmentTranscriptMaxRunes {
			transcript = string([]rune(transcript)[:attachmentTranscriptMaxRunes]) + " […transcrição cortada]"
		}
		fmt.Fprintf(&out, "\n  Transcrição automática (%s): %q", file.Transcriber, transcript)
	}
	return out.String()
}

func attachmentKindLabel(kind string) string {
	switch kind {
	case store.WorkspaceChatAttachmentImage:
		return "imagem"
	case store.WorkspaceChatAttachmentAudio:
		return "áudio"
	default:
		return "arquivo"
	}
}

func promptWithAttachments(prompt string, files []SingleTurnAttachment) string {
	if block := RenderSingleTurnAttachments(files); block != "" {
		return prompt + "\n\n" + block
	}
	return prompt
}

// attachmentArgs uses what each CLI offers to receive files: the image or file
// itself where that exists, otherwise the permission to read the directory. A
// CLI without either still gets the paths in the prompt. The flags go last
// because some of them accept a list and would swallow the prompt.
func attachmentArgs(providerID, dir string, files []SingleTurnAttachment) []string {
	if dir == "" {
		return nil
	}
	var args []string
	switch strings.ToLower(providerID) {
	case "claude", "omp", "agy":
		return []string{"--add-dir=" + dir}
	case "codex":
		for _, file := range files {
			if file.Kind == store.WorkspaceChatAttachmentImage {
				args = append(args, "--image="+file.Path)
			}
		}
	case "opencode":
		for _, file := range files {
			// OpenCode refuses the whole turn on a type its model cannot take.
			if file.Kind == store.WorkspaceChatAttachmentImage || file.Kind == store.WorkspaceChatAttachmentText {
				args = append(args, "--file="+file.Path)
			}
		}
	}
	return args
}

// attachmentMounts keeps the files readable inside the sandbox even when the
// data directory lives in a place the sandbox hides.
func attachmentMounts(dir string) []sandbox.HostMount {
	if dir == "" || !filepath.IsAbs(dir) {
		return nil
	}
	return []sandbox.HostMount{{Path: dir}}
}
