package app

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/conversation"
)

func TestResolveProfileSelection(t *testing.T) {
	tests := []struct {
		input       string
		profileName string
		balanced    bool
	}{
		{input: "work", profileName: "work"},
		{input: " auto ", balanced: true},
		{input: "balance", balanced: true},
		{input: "BALANCED", balanced: true},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			profileName, balanced := resolveProfileSelection(test.input)
			if profileName != test.profileName || balanced != test.balanced {
				t.Fatalf("resolveProfileSelection(%q) = (%q, %t), want (%q, %t)", test.input, profileName, balanced, test.profileName, test.balanced)
			}
		})
	}
}

func TestLatestConversationForProfile(t *testing.T) {
	convs := []conversation.Conversation{
		{ID: "c1", Provider: "agy", Profile: "p1", Workspace: "/ws", LastModified: time.Now().Add(-time.Hour)},
		{ID: "c2", Provider: "agy", Profile: "p2", Workspace: "/ws", LastModified: time.Now()},
	}
	latest := latestConversationForProfile(convs, "agy", "", "/ws")
	if latest.ID != "c2" {
		t.Fatalf("expected c2, got %s", latest.ID)
	}
	// Explicit profile filter
	latestP1 := latestConversationForProfile(convs, "agy", "p1", "/ws")
	if latestP1.ID != "c1" {
		t.Fatalf("expected c1 for p1, got %s", latestP1.ID)
	}
}
