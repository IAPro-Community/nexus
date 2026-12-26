package store

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

func TestTerminalInputReceiptClaimsAreDurableAndIdempotent(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "terminal-input-receipts.db")
	st, err := Open(databasePath)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	claim, err := st.ClaimTerminalInput(ctx, "agent-a", "prompt-1", "review this change")
	if err != nil {
		t.Fatal(err)
	}
	if claim != TerminalInputReceiptClaimed {
		t.Fatalf("first claim=%q want %q", claim, TerminalInputReceiptClaimed)
	}

	claim, err = st.ClaimTerminalInput(ctx, "agent-a", "prompt-1", "review this change")
	if err != nil {
		t.Fatal(err)
	}
	if claim != TerminalInputReceiptPending {
		t.Fatalf("unconfirmed duplicate=%q want %q", claim, TerminalInputReceiptPending)
	}

	claim, err = st.ClaimTerminalInput(ctx, "agent-a", "prompt-1", "different payload")
	if err != nil {
		t.Fatal(err)
	}
	if claim != TerminalInputReceiptPayloadChange {
		t.Fatalf("reused ID with changed payload=%q want %q", claim, TerminalInputReceiptPayloadChange)
	}

	if err := st.AcknowledgeTerminalInput(ctx, "agent-a", "prompt-1"); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	st, err = Open(databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	claim, err = st.ClaimTerminalInput(ctx, "agent-a", "prompt-1", "review this change")
	if err != nil {
		t.Fatal(err)
	}
	if claim != TerminalInputReceiptAcknowledged {
		t.Fatalf("confirmed duplicate=%q want %q", claim, TerminalInputReceiptAcknowledged)
	}

	claim, err = st.ClaimTerminalInput(ctx, "agent-b", "prompt-1", "review this change")
	if err != nil {
		t.Fatal(err)
	}
	if claim != TerminalInputReceiptClaimed {
		t.Fatalf("same ID on a different Agent=%q want %q", claim, TerminalInputReceiptClaimed)
	}
}

func TestTerminalInputReceiptConcurrentClaimHasOneWinner(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "terminal-input-receipts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	const contenders = 8
	start := make(chan struct{})
	results := make(chan TerminalInputReceiptClaim, contenders)
	errors := make(chan error, contenders)
	var workers sync.WaitGroup
	workers.Add(contenders)
	for range contenders {
		go func() {
			defer workers.Done()
			<-start
			claim, claimErr := st.ClaimTerminalInput(
				context.Background(), "agent-a", "shared-prompt", "do this once",
			)
			results <- claim
			errors <- claimErr
		}()
	}
	close(start)
	workers.Wait()
	close(results)
	close(errors)

	claimed := 0
	for claim := range results {
		if claim == TerminalInputReceiptClaimed {
			claimed++
		} else if claim != TerminalInputReceiptPending {
			t.Errorf("concurrent claim=%q want claimed or pending", claim)
		}
	}
	for claimErr := range errors {
		if claimErr != nil {
			t.Errorf("concurrent claim failed: %v", claimErr)
		}
	}
	if claimed != 1 {
		t.Fatalf("claimed count=%d want 1", claimed)
	}
}

func TestReleaseTerminalInputClaimAllowsRetryOnlyBeforeAcknowledgement(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "terminal-input-receipts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	if claim, err := st.ClaimTerminalInput(ctx, "agent-a", "retry-me", "prompt"); err != nil || claim != TerminalInputReceiptClaimed {
		t.Fatalf("initial claim=(%q,%v), want claimed", claim, err)
	}
	if err := st.ReleaseTerminalInputClaim(ctx, "agent-a", "retry-me"); err != nil {
		t.Fatalf("release definitely rejected input: %v", err)
	}
	if claim, err := st.ClaimTerminalInput(ctx, "agent-a", "retry-me", "prompt"); err != nil || claim != TerminalInputReceiptClaimed {
		t.Fatalf("retry claim=(%q,%v), want claimed", claim, err)
	}
	if err := st.AcknowledgeTerminalInput(ctx, "agent-a", "retry-me"); err != nil {
		t.Fatalf("acknowledge retry: %v", err)
	}
	if err := st.ReleaseTerminalInputClaim(ctx, "agent-a", "retry-me"); err != nil {
		t.Fatalf("release acknowledged input should be a no-op: %v", err)
	}
	if claim, err := st.ClaimTerminalInput(ctx, "agent-a", "retry-me", "prompt"); err != nil || claim != TerminalInputReceiptAcknowledged {
		t.Fatalf("confirmed duplicate=(%q,%v), want acknowledged", claim, err)
	}
}
