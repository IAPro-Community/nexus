package security

import (
	"strings"
	"testing"
)

func TestRedactUnfinishedPrivateKey(t *testing.T) {
	input := "response\n-----BEGIN PRIVATE KEY-----\npartial-key-material"
	got := Redact(input)
	if strings.Contains(got, "partial-key-material") || !strings.Contains(got, "[REDACTED_PRIVATE_KEY]") {
		t.Fatal("unfinished private key not redacted")
	}
}
