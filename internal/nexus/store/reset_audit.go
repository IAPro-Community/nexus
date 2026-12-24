package store

import (
	"context"
	"database/sql"
)

// AuditResetDecision commits a local policy change or a reservation alongside
// its audit entry. The caller supplies an opaque account digest, never a
// provider ID, credential, raw RPC response or preview token.
func AuditResetDecision(tx *sql.Tx, subject, decision, trigger string) error {
	actor := "local-controller"
	if trigger == "expiry" || trigger == "blocked" {
		actor = "capacity-monitor"
	}
	_, err := appendAuditTx(context.Background(), tx, AuditAppendRequest{
		Actor: actor, Subject: subject, Action: "quota.reset", Decision: decision, Reason: trigger,
	})
	return err
}
