package workspacechat

import (
	"strings"
	"unicode/utf8"
)

// safePreviewPrefix releases only complete lines before any potential
// credential boundary. The existing whole-response redactor still runs
// before persistence. A credential marker may span lines or precede an
// unfinished PEM block, so defer the entire remaining suffix until terminal
// redaction rather than guessing a finite lookbehind. This intentionally
// favors secrecy over incremental output for credential-related text.
func safePreviewPrefix(text string) string {
	if !utf8.ValidString(text) {
		return ""
	}
	end := 0
	for rest := text; ; {
		line, tail, ok := strings.Cut(rest, "\n")
		if !ok {
			break
		}
		lower := strings.ToLower(line)
		for _, marker := range []string{
			"bearer", "auth", "api_key", "api-key", "apikey", "secret",
			"token", "password", "cookie", "passwd", "credential",
			"-----begin", "://", "sk-", "ya29.", "eyj", "ghp_", "gho_",
			"ghu_", "ghs_", "ghr_", "github_pat_", "akia", "abia", "acca", "asia",
		} {
			if strings.Contains(lower, marker) {
				return text[:end]
			}
		}
		end += len(line) + 1
		rest = tail
	}
	return text[:end]
}
