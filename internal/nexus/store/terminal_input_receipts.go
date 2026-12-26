package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// TerminalInputReceiptClaim describes the result of reserving an identified
// terminal input. A pending receipt is deliberately not retryable: the host
// may have received some or all of the bytes before the connection failed.
type TerminalInputReceiptClaim string

const (
	TerminalInputReceiptClaimed       TerminalInputReceiptClaim = "claimed"
	TerminalInputReceiptPending       TerminalInputReceiptClaim = "pending"
	TerminalInputReceiptAcknowledged  TerminalInputReceiptClaim = "acknowledged"
	TerminalInputReceiptPayloadChange TerminalInputReceiptClaim = "payload_changed"
)

// ClaimTerminalInput reserves an input ID for one agent. The durable record
// contains a digest instead of prompt text so a later browser cannot replay a
// confirmed or ambiguous write and the database does not duplicate user text.
func (s *Store) ClaimTerminalInput(
	ctx context.Context,
	agentID string,
	inputID string,
	payload string,
) (TerminalInputReceiptClaim, error) {
	agentID = strings.TrimSpace(agentID)
	inputID = strings.TrimSpace(inputID)
	if agentID == "" || inputID == "" || len(inputID) > 64 || payload == "" {
		return "", errors.New("agent ID, input ID, and payload are required")
	}

	digest := sha256.Sum256([]byte(payload))
	payloadHash := hex.EncodeToString(digest[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin terminal input receipt claim: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `INSERT INTO terminal_input_receipts
		(agent_id, input_id, payload_sha256, state)
		VALUES (?, ?, ?, 'pending')
		ON CONFLICT(agent_id, input_id) DO NOTHING`, agentID, inputID, payloadHash)
	if err != nil {
		return "", fmt.Errorf("claim terminal input receipt: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("count terminal input receipt claim: %w", err)
	}
	if inserted == 1 {
		if err := tx.Commit(); err != nil {
			return "", fmt.Errorf("commit terminal input receipt claim: %w", err)
		}
		return TerminalInputReceiptClaimed, nil
	}

	var storedHash string
	var state string
	if err := tx.QueryRowContext(ctx, `SELECT payload_sha256, state
		FROM terminal_input_receipts WHERE agent_id = ? AND input_id = ?`, agentID, inputID).
		Scan(&storedHash, &state); err != nil {
		return "", fmt.Errorf("read terminal input receipt: %w", err)
	}
	if storedHash != payloadHash {
		return TerminalInputReceiptPayloadChange, nil
	}
	if state == "acknowledged" {
		return TerminalInputReceiptAcknowledged, nil
	}
	return TerminalInputReceiptPending, nil
}

// AcknowledgeTerminalInput records that Nexus definitively consumed the input
// frame. It does not assert that a provider PTY processed the bytes.
func (s *Store) AcknowledgeTerminalInput(ctx context.Context, agentID, inputID string) error {
	agentID = strings.TrimSpace(agentID)
	inputID = strings.TrimSpace(inputID)
	if agentID == "" || inputID == "" {
		return errors.New("agent ID and input ID are required")
	}
	result, err := s.db.ExecContext(ctx, `UPDATE terminal_input_receipts
		SET state = 'acknowledged', updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		WHERE agent_id = ? AND input_id = ?`, agentID, inputID)
	if err != nil {
		return fmt.Errorf("acknowledge terminal input receipt: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count acknowledged terminal input receipt: %w", err)
	}
	if updated != 1 {
		return errors.New("terminal input receipt was not claimed")
	}
	return nil
}

// ReleaseTerminalInputClaim removes a receipt only while it is pending. It is
// used when the caller has definitive proof that no bytes were accepted by the
// host, so the same delivery ID can be retried safely. Ambiguous and confirmed
// receipts remain durable and continue to prevent replay.
func (s *Store) ReleaseTerminalInputClaim(ctx context.Context, agentID, inputID string) error {
	agentID = strings.TrimSpace(agentID)
	inputID = strings.TrimSpace(inputID)
	if agentID == "" || inputID == "" {
		return errors.New("agent ID and input ID are required")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM terminal_input_receipts
		WHERE agent_id = ? AND input_id = ? AND state = 'pending'`, agentID, inputID); err != nil {
		return fmt.Errorf("release terminal input receipt claim: %w", err)
	}
	return nil
}
