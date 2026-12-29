package store

import (
	"crypto/sha256"
	"encoding/json"
	"time"
)

// ReserveModelRequest is a one-way claim made before dispatch. A timed-out
// provider might still have billed the request. Never release the claim just
// because a reply was lost, edited, cleared or aged out of the conversation.
func (t *NexThread) ReserveModelRequest(requestID string, now time.Time) error {
	key, err := json.Marshal([2]string{t.scope, requestID})
	if err != nil {
		return err
	}
	digest := sha256.Sum256(key)
	tx, err := t.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM nex_model_requests WHERE expires_at <= ?", now.Unix()); err != nil {
		return err
	}
	if err := t.checkWritable(tx); err != nil {
		return err
	}
	// Avoid a billable dispatch when retention cannot safely commit the reply.
	if err := t.checkExchangePairs(tx); err != nil {
		return err
	}
	result, err := tx.Exec(`INSERT INTO nex_model_requests (digest,expires_at) VALUES (?,?)
		ON CONFLICT(digest) DO NOTHING`, digest[:], now.Add(24*time.Hour).Unix())
	if err != nil {
		return err
	}
	claimed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if claimed != 1 {
		return ErrNexConversationConflict
	}
	return tx.Commit()
}
