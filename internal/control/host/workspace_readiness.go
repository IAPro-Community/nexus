package host

import (
	"os"
	"strings"
)

// Dedicated chat turns use the official Maestro router before dispatch and
// carry its validated route in the ACP prompt. Disable only duplicate native
// routing in this child; do not change the user's installed hooks or settings.
// Transport readiness is NOT proof of hook loading or skill execution.
func workspaceChatEnv(env []string, dedicated bool) []string {
	if env == nil {
		env = os.Environ()
	}
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "NEXUS_MAESTRO_READY_DIR") || strings.EqualFold(key, "NEXUS_MAESTRO_READY_NONCE") ||
			(dedicated && strings.EqualFold(key, "MAESTRO_HARNESS_ROUTING")) {
			continue
		}
		result = append(result, entry)
	}
	if dedicated {
		result = append(result, "MAESTRO_HARNESS_ROUTING=off")
	}
	return result
}
