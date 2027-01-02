package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// ErrRemoteResumeGrantInvalid is returned when a resume token does not match
// an active, unexpired, non-revoked grant for the requested host.
var ErrRemoteResumeGrantInvalid = errors.New("remote resume grant invalid or revoked")

// RemoteResumeGrant represents a durable, rotating resume handle issued to a
// paired remote browser on a stable HTTPS origin. Only the SHA-256 hash of the
// cookie token is stored.
type RemoteResumeGrant struct {
	GrantID         string
	TokenHash       string
	Host            string
	Role            string
	DeviceID        string
	DeviceLabel     string
	DeviceKind      string
	ConnectDeviceID string
	CreatedAt       int64
	LastUsedAt      int64
	ExpiresAt       int64
	RevokedAt       int64
}

// CreateRemoteResumeGrant inserts a new rotating resume grant.
func (s *Store) CreateRemoteResumeGrant(ctx context.Context, grant RemoteResumeGrant) error {
	if s == nil || s.db == nil {
		return errors.New("store unavailable")
	}
	if strings.TrimSpace(grant.GrantID) == "" || strings.TrimSpace(grant.TokenHash) == "" ||
		strings.TrimSpace(grant.Host) == "" || strings.TrimSpace(grant.Role) == "" ||
		strings.TrimSpace(grant.DeviceID) == "" {
		return errors.New("remote resume grant fields are required")
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO remote_resume_grants (
			grant_id, token_hash, host, role, device_id, device_label, device_kind,
			connect_device_id, created_at, last_used_at, expires_at, revoked_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)
	`,
		grant.GrantID,
		grant.TokenHash,
		strings.ToLower(strings.TrimSpace(grant.Host)),
		grant.Role,
		grant.DeviceID,
		grant.DeviceLabel,
		grant.DeviceKind,
		grant.ConnectDeviceID,
		grant.CreatedAt,
		grant.LastUsedAt,
		grant.ExpiresAt,
	)
	return err
}

// ConsumeAndRotateRemoteResumeGrant atomically validates a presented resume
// token hash for host, confirms any linked Remote Connect device grant is still
// active, rotates the token hash, and extends its expiry.
func (s *Store) ConsumeAndRotateRemoteResumeGrant(
	ctx context.Context,
	oldTokenHash, newTokenHash, host string,
	now, newExpiresAt int64,
) (RemoteResumeGrant, error) {
	if s == nil || s.db == nil {
		return RemoteResumeGrant{}, ErrRemoteResumeGrantInvalid
	}
	host = strings.ToLower(strings.TrimSpace(host))
	if oldTokenHash == "" || newTokenHash == "" || host == "" || oldTokenHash == newTokenHash {
		return RemoteResumeGrant{}, ErrRemoteResumeGrantInvalid
	}

	conn, err := s.db.Conn(ctx)
	if err != nil {
		return RemoteResumeGrant{}, err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return RemoteResumeGrant{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	var g RemoteResumeGrant
	err = conn.QueryRowContext(ctx, `
		SELECT grant_id, token_hash, host, role, device_id, device_label, device_kind,
		       connect_device_id, created_at, last_used_at, expires_at, revoked_at
		FROM remote_resume_grants
		WHERE token_hash = ?
	`, oldTokenHash).Scan(
		&g.GrantID, &g.TokenHash, &g.Host, &g.Role, &g.DeviceID, &g.DeviceLabel, &g.DeviceKind,
		&g.ConnectDeviceID, &g.CreatedAt, &g.LastUsedAt, &g.ExpiresAt, &g.RevokedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RemoteResumeGrant{}, ErrRemoteResumeGrantInvalid
		}
		return RemoteResumeGrant{}, err
	}
	if g.RevokedAt != 0 || g.ExpiresAt <= now || g.Host != host {
		return RemoteResumeGrant{}, ErrRemoteResumeGrantInvalid
	}
	if g.ConnectDeviceID != "" {
		var revokedAt int64
		devErr := conn.QueryRowContext(ctx, `
			SELECT revoked_at FROM remoteconnect_device_grants WHERE device_id = ? LIMIT 1
		`, g.ConnectDeviceID).Scan(&revokedAt)
		if devErr != nil || revokedAt != 0 {
			return RemoteResumeGrant{}, ErrRemoteResumeGrantInvalid
		}
	}

	res, err := conn.ExecContext(ctx, `
		UPDATE remote_resume_grants
		SET token_hash = ?, last_used_at = ?, expires_at = ?
		WHERE grant_id = ? AND token_hash = ? AND revoked_at = 0
	`, newTokenHash, now, newExpiresAt, g.GrantID, oldTokenHash)
	if err != nil {
		return RemoteResumeGrant{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil || affected != 1 {
		return RemoteResumeGrant{}, ErrRemoteResumeGrantInvalid
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return RemoteResumeGrant{}, err
	}
	committed = true
	g.TokenHash = newTokenHash
	g.LastUsedAt = now
	g.ExpiresAt = newExpiresAt
	return g, nil
}

// RevokeRemoteResumeGrantsByDevice marks all resume grants for a device revoked.
func (s *Store) RevokeRemoteResumeGrantsByDevice(ctx context.Context, deviceID string, now int64) error {
	if s == nil || s.db == nil || strings.TrimSpace(deviceID) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE remote_resume_grants SET revoked_at = ? WHERE device_id = ? AND revoked_at = 0
	`, now, deviceID)
	return err
}

// RevokeRemoteResumeGrantsByConnectDevice marks all resume grants linked to a
// Remote Connect device revoked.
func (s *Store) RevokeRemoteResumeGrantsByConnectDevice(ctx context.Context, connectDeviceID string, now int64) error {
	if s == nil || s.db == nil || strings.TrimSpace(connectDeviceID) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE remote_resume_grants SET revoked_at = ? WHERE connect_device_id = ? AND revoked_at = 0
	`, now, connectDeviceID)
	return err
}

// PruneExpiredRemoteResumeGrants deletes expired or revoked resume rows.
func (s *Store) PruneExpiredRemoteResumeGrants(ctx context.Context, now int64) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM remote_resume_grants WHERE revoked_at != 0 OR expires_at <= ?
	`, now)
	return err
}
