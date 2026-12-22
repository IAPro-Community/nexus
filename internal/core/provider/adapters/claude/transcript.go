package claude

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"
)

const (
	// Transcripts reach tens of megabytes; listing reads only both ends. The
	// head holds cwd, entrypoint and the first prompt, the tail holds the latest
	// title records.
	transcriptHeadBytes = 256 * 1024
	transcriptTailBytes = 128 * 1024
	transcriptTitleMax  = 100
)

type transcriptMeta struct {
	Title      string
	CWD        string
	Automation bool
}

var (
	commandArgsPattern = regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)
	wrapperTagPattern  = regexp.MustCompile(`</?pasted_content[^>]*>`)
	projectNamePattern = regexp.MustCompile(`[^a-zA-Z0-9]`)
)

// ProjectDirName mirrors how Claude Code names the per-project transcript folder.
func ProjectDirName(workspacePath string) string {
	return projectNamePattern.ReplaceAllString(workspacePath, "-")
}

type transcriptRecord struct {
	Type        string `json:"type"`
	IsMeta      bool   `json:"isMeta"`
	CWD         string `json:"cwd"`
	Entrypoint  string `json:"entrypoint"`
	AITitle     string `json:"aiTitle"`
	CustomTitle string `json:"customTitle"`
	Message     struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// readTranscriptMeta extracts listing metadata. It never fails: an unreadable or
// unknown transcript simply yields empty fields.
func readTranscriptMeta(path string) transcriptMeta {
	var meta transcriptMeta
	f, err := os.Open(path)
	if err != nil {
		return meta
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return meta
	}

	var prompt, aiTitle, customTitle string
	visit := func(line []byte) {
		var rec transcriptRecord
		if json.Unmarshal(line, &rec) != nil {
			return
		}
		if meta.CWD == "" {
			meta.CWD = rec.CWD
		}
		if strings.HasPrefix(rec.Entrypoint, "sdk") {
			meta.Automation = true
		}
		switch rec.Type {
		case "ai-title":
			aiTitle = rec.AITitle
		case "custom-title":
			customTitle = rec.CustomTitle
		case "user":
			if prompt == "" && !rec.IsMeta {
				prompt = promptText(rec.Message.Content)
			}
		}
	}

	scanLines(io.LimitReader(f, transcriptHeadBytes), false, visit)
	if info.Size() > transcriptHeadBytes {
		offset := max(info.Size()-transcriptTailBytes, transcriptHeadBytes)
		if _, err := f.Seek(offset, io.SeekStart); err == nil {
			scanLines(f, true, visit)
		}
	}

	for _, candidate := range []string{customTitle, aiTitle, prompt} {
		if title := compactTitle(candidate); title != "" {
			meta.Title = title
			break
		}
	}
	return meta
}

// scanLines visits each line of a bounded window. A window that starts mid-file
// drops its first, truncated line.
func scanLines(r io.Reader, dropFirst bool, visit func([]byte)) {
	data, err := io.ReadAll(r)
	if err != nil {
		return
	}
	lines := bytes.Split(data, []byte("\n"))
	if dropFirst && len(lines) > 0 {
		lines = lines[1:]
	}
	for _, line := range lines {
		if len(line) > 0 {
			visit(line)
		}
	}
}

// promptText returns the text the user typed, ignoring slash commands without
// arguments and harness-injected blocks.
func promptText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		var blocks []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(raw, &blocks) != nil {
			return ""
		}
		var parts []string
		for _, block := range blocks {
			if block.Type == "text" {
				parts = append(parts, block.Text)
			}
		}
		text = strings.Join(parts, " ")
	}
	text = strings.TrimSpace(wrapperTagPattern.ReplaceAllString(text, " "))
	if strings.HasPrefix(text, "<command-") {
		if m := commandArgsPattern.FindStringSubmatch(text); m != nil {
			return strings.TrimSpace(m[1])
		}
		return ""
	}
	if strings.HasPrefix(text, "<") {
		return ""
	}
	return text
}

func compactTitle(s string) string {
	runes := []rune(strings.Join(strings.Fields(s), " "))
	if len(runes) > transcriptTitleMax {
		runes = runes[:transcriptTitleMax]
	}
	return string(runes)
}
