package nexus

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/sandbox"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// attachmentTranscriptMaxBytes is shared by every audio of a message: Linux
// refuses a single argument above 128 KiB, and the sandbox passes the whole
// command as one. The whole transcript stays in the conversation.
const attachmentTranscriptMaxBytes = 36_000

// attachmentHistoryMaxBytes is the same limit for files of earlier messages.
const attachmentHistoryMaxBytes = 1_200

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
	return renderAttachments(files, attachmentTranscriptMaxBytes)
}

// RenderHistoryMessage is what a later turn knows about an earlier message.
// The files come whole, before the text, because history entries are cut at
// their end.
func RenderHistoryMessage(text string, files []SingleTurnAttachment) string {
	block := renderAttachments(files, attachmentHistoryMaxBytes)
	if block == "" {
		return text
	}
	return block + "\n\n" + text
}

func cutUTF8(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit] + " […transcrição cortada]"
}

func renderAttachments(files []SingleTurnAttachment, transcriptBytes int) string {
	if len(files) == 0 {
		return ""
	}
	spoken := 0
	for _, file := range files {
		if strings.TrimSpace(file.Transcript) != "" {
			spoken++
		}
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
		transcript := cutUTF8(file.Transcript, transcriptBytes/spoken)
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
