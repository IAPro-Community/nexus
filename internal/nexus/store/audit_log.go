package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The governance audit ledger is an append-only hash chain. It records who
// decided what, about which subject, and why — never prompts, token counts or
// transcript content. A mistake is corrected by appending a compensating
// entry; the previous entry is never rewritten, and the database triggers
// installed with the schema refuse UPDATE and DELETE outright.
//
// Every entry hash covers the sequence, timestamp, actor, action, subject,
// decision, reason and the hash of the previous entry. Breaking the chain is
// therefore detectable without trusting the writer: a forged row cannot
// reproduce the hash its successor expects.

const (
	auditActorMaxLen    = 200
	auditActionMaxLen   = 200
	auditSubjectMaxLen  = 400
	auditDecisionMaxLen = 120
	auditReasonMaxLen   = 2000
)

var (
	// ErrAuditEntryInvalid rejects entries that cannot describe a decision.
	ErrAuditEntryInvalid = errors.New("invalid audit entry")
	// ErrAuditChainBroken reports a hash-chain discontinuity.
	ErrAuditChainBroken = errors.New("audit chain integrity failure")
)

// AuditEntry is one immutable decision record.
type AuditEntry struct {
	Sequence     int64     `json:"sequence"`
	RecordedAt   time.Time `json:"recorded_at"`
	Actor        string    `json:"actor"`
	Action       string    `json:"action"`
	Subject      string    `json:"subject"`
	Decision     string    `json:"decision"`
	Reason       string    `json:"reason,omitempty"`
	PreviousHash string    `json:"previous_hash,omitempty"`
	EntryHash    string    `json:"entry_hash"`
}

// AuditAppendRequest carries the decision metadata to record.
type AuditAppendRequest struct {
	Actor    string
	Action   string
	Subject  string
	Decision string
	Reason   string
}

// AuditChainReport is the read-only result of verifying the whole ledger.
type AuditChainReport struct {
	Entries         int64  `json:"entries"`
	HeadHash        string `json:"head_hash,omitempty"`
	BrokenSequence  int64  `json:"broken_sequence,omitempty"`
	ExpectedHash    string `json:"expected_hash,omitempty"`
	ActualHash      string `json:"actual_hash,omitempty"`
	MissingSequence int64  `json:"missing_sequence,omitempty"`
	FirstRecordedAt string `json:"first_recorded_at,omitempty"`
	LastRecordedAt  string `json:"last_recorded_at,omitempty"`
}

type auditActorKey struct{}

// WithAuditActor tags a context with the identity responsible for a write.
// Manager mutations record their audit entry in the same transaction as the
// change, so a context without an actor still produces an entry attributed to
// "system" rather than silently skipping the audit trail.
func WithAuditActor(ctx context.Context, actor string) context.Context {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ctx
	}
	return context.WithValue(ctx, auditActorKey{}, actor)
}

func auditActorFromContext(ctx context.Context) string {
	if ctx != nil {
		if actor, ok := ctx.Value(auditActorKey{}).(string); ok && strings.TrimSpace(actor) != "" {
			return strings.TrimSpace(actor)
		}
	}
	return "system"
}

// AppendAuditEntry adds one decision to the chain. The sequence and both
// hashes are derived inside the transaction; callers cannot choose them.
func (s *Store) AppendAuditEntry(request AuditAppendRequest) (AuditEntry, error) {
	// The public API requires an explicit actor. Only internal manager
	// mutations fall back to the actor carried by the request context.
	if strings.TrimSpace(request.Actor) == "" {
		return AuditEntry{}, fmt.Errorf("%w: actor is required", ErrAuditEntryInvalid)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return AuditEntry{}, fmt.Errorf("begin audit append: %w", err)
	}
	defer tx.Rollback()
	entry, err := appendAuditTx(context.Background(), tx, request)
	if err != nil {
		return AuditEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return AuditEntry{}, fmt.Errorf("commit audit entry: %w", err)
	}
	return entry, nil
}

// appendAuditTx appends inside a caller transaction so a manager write and
// its audit record commit together or not at all.
func appendAuditTx(ctx context.Context, tx *sql.Tx, request AuditAppendRequest) (AuditEntry, error) {
	entry := AuditEntry{
		RecordedAt: time.Now().UTC(),
		Actor:      strings.TrimSpace(request.Actor),
		Action:     strings.TrimSpace(request.Action),
		Subject:    strings.TrimSpace(request.Subject),
		Decision:   strings.TrimSpace(request.Decision),
		Reason:     strings.TrimSpace(request.Reason),
	}
	if entry.Actor == "" {
		entry.Actor = auditActorFromContext(ctx)
	}
	if err := validateAuditEntry(entry); err != nil {
		return AuditEntry{}, err
	}

	var headSequence int64
	var headHash sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence), 0),
		COALESCE((SELECT entry_hash FROM audit_log WHERE sequence = (SELECT MAX(sequence) FROM audit_log)), '')
		FROM audit_log`).Scan(&headSequence, &headHash); err != nil {
		return AuditEntry{}, fmt.Errorf("read audit head: %w", err)
	}

	entry.Sequence = headSequence + 1
	entry.PreviousHash = headHash.String
	entry.EntryHash = auditEntryHash(entry)

	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_log(
		sequence, recorded_at, actor, action, subject, decision, reason,
		previous_hash, entry_hash) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.Sequence, entry.RecordedAt.Format(time.RFC3339Nano), entry.Actor, entry.Action,
		entry.Subject, entry.Decision, entry.Reason, entry.PreviousHash, entry.EntryHash); err != nil {
		return AuditEntry{}, fmt.Errorf("insert audit entry: %w", err)
	}
	return entry, nil
}

// ListAuditEntries returns the most recent entries in sequence order. A limit
// of zero or less returns the whole ledger.
func (s *Store) ListAuditEntries(limit int) ([]AuditEntry, error) {
	query := `SELECT sequence, recorded_at, actor, action, subject, decision, reason,
		previous_hash, entry_hash FROM audit_log ORDER BY sequence`
	args := []any{}
	if limit > 0 {
		query = `SELECT sequence, recorded_at, actor, action, subject, decision, reason,
			previous_hash, entry_hash FROM (
				SELECT * FROM audit_log ORDER BY sequence DESC LIMIT ?
			) ORDER BY sequence`
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit entries: %w", err)
	}
	defer rows.Close()

	entries := []AuditEntry{}
	for rows.Next() {
		entry, scanErr := scanAuditEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// VerifyAuditChain recomputes every entry hash and checks the previous-hash
// linkage and sequence continuity. It returns ErrAuditChainBroken, together
// with the report naming the first offending sequence, when the ledger was
// modified outside AppendAuditEntry.
func (s *Store) VerifyAuditChain() (AuditChainReport, error) {
	entries, err := s.ListAuditEntries(0)
	if err != nil {
		return AuditChainReport{}, err
	}

	report := AuditChainReport{Entries: int64(len(entries))}
	expectedPrevious := ""
	expectedSequence := int64(1)
	for _, entry := range entries {
		if entry.Sequence != expectedSequence {
			report.BrokenSequence = entry.Sequence
			report.MissingSequence = expectedSequence
			return report, fmt.Errorf("%w: sequence %d where %d was expected",
				ErrAuditChainBroken, entry.Sequence, expectedSequence)
		}
		if entry.PreviousHash != expectedPrevious {
			report.BrokenSequence = entry.Sequence
			report.ExpectedHash = expectedPrevious
			report.ActualHash = entry.PreviousHash
			return report, fmt.Errorf("%w: sequence %d does not link to the previous entry",
				ErrAuditChainBroken, entry.Sequence)
		}
		if got := auditEntryHash(entry); got != entry.EntryHash {
			report.BrokenSequence = entry.Sequence
			report.ExpectedHash = got
			report.ActualHash = entry.EntryHash
			return report, fmt.Errorf("%w: sequence %d hash mismatch", ErrAuditChainBroken, entry.Sequence)
		}
		expectedPrevious = entry.EntryHash
		expectedSequence++
	}
	report.HeadHash = expectedPrevious
	if len(entries) > 0 {
		report.FirstRecordedAt = entries[0].RecordedAt.Format(time.RFC3339)
		report.LastRecordedAt = entries[len(entries)-1].RecordedAt.Format(time.RFC3339)
	}
	return report, nil
}

func validateAuditEntry(entry AuditEntry) error {
	for _, field := range []struct {
		name  string
		value string
		max   int
	}{
		{"actor", entry.Actor, auditActorMaxLen},
		{"action", entry.Action, auditActionMaxLen},
		{"subject", entry.Subject, auditSubjectMaxLen},
		{"decision", entry.Decision, auditDecisionMaxLen},
	} {
		if field.value == "" {
			return fmt.Errorf("%w: %s is required", ErrAuditEntryInvalid, field.name)
		}
		if len(field.value) > field.max {
			return fmt.Errorf("%w: %s exceeds %d bytes", ErrAuditEntryInvalid, field.name, field.max)
		}
	}
	if len(entry.Reason) > auditReasonMaxLen {
		return fmt.Errorf("%w: reason exceeds %d bytes", ErrAuditEntryInvalid, auditReasonMaxLen)
	}
	return nil
}

// auditEntryHash is the canonical digest of one entry. Field order is part of
// the contract: changing it invalidates every existing chain.
func auditEntryHash(entry AuditEntry) string {
	var b strings.Builder
	b.WriteString(strconv.FormatInt(entry.Sequence, 10))
	b.WriteByte('\n')
	b.WriteString(entry.RecordedAt.UTC().Format(time.RFC3339Nano))
	b.WriteByte('\n')
	for _, field := range []string{entry.Actor, entry.Action, entry.Subject, entry.Decision, entry.Reason, entry.PreviousHash} {
		b.WriteString(field)
		b.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func scanAuditEntry(scanner interface{ Scan(...any) error }) (AuditEntry, error) {
	var entry AuditEntry
	var recordedAt string
	if err := scanner.Scan(&entry.Sequence, &recordedAt, &entry.Actor, &entry.Action,
		&entry.Subject, &entry.Decision, &entry.Reason, &entry.PreviousHash, &entry.EntryHash); err != nil {
		return AuditEntry{}, fmt.Errorf("scan audit entry: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, recordedAt)
	if err != nil {
		return AuditEntry{}, fmt.Errorf("parse audit recorded_at: %w", err)
	}
	entry.RecordedAt = parsed.UTC()
	return entry, nil
}

// repairAuditLogSchema guarantees the audit table and its append-only
// triggers exist. Migrations are recorded by version, so a database restored
// from a partial backup can carry the version without the table; it can also
// carry the table created before the triggers existed. Both cases are repaired
// here, idempotently, on every open.
func (s *Store) repairAuditLogSchema() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS audit_log (
		sequence INTEGER PRIMARY KEY,
		recorded_at TEXT NOT NULL,
		actor TEXT NOT NULL CHECK (length(actor) > 0),
		action TEXT NOT NULL CHECK (length(action) > 0),
		subject TEXT NOT NULL CHECK (length(subject) > 0),
		decision TEXT NOT NULL CHECK (length(decision) > 0),
		reason TEXT NOT NULL DEFAULT '',
		previous_hash TEXT NOT NULL DEFAULT '',
		entry_hash TEXT NOT NULL CHECK (length(entry_hash) = 64)
	)`); err != nil {
		return fmt.Errorf("create audit_log: %w", err)
	}
	if _, err := s.db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS audit_log_entry_hash ON audit_log(entry_hash)`); err != nil {
		return fmt.Errorf("create audit_log index: %w", err)
	}
	// One statement per Exec: the driver rejects multi-statement strings, and
	// the trigger body legitimately contains semicolons.
	for _, trigger := range []string{
		`CREATE TRIGGER IF NOT EXISTS audit_log_no_update BEFORE UPDATE ON audit_log
		BEGIN SELECT RAISE(ABORT, 'audit_log is append-only'); END`,
		`CREATE TRIGGER IF NOT EXISTS audit_log_no_delete BEFORE DELETE ON audit_log
		BEGIN SELECT RAISE(ABORT, 'audit_log is append-only'); END`,
	} {
		if _, err := s.db.Exec(trigger); err != nil {
			return fmt.Errorf("create audit_log trigger: %w", err)
		}
	}
	return nil
}
