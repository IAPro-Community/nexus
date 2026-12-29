package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	remoteResumeCookieName = "ai_control_remote_resume"
	remoteResumeTTL        = 30 * 24 * time.Hour
)

var errRemoteResumeTransportNotHTTPS = errors.New("remote resume requires verified HTTPS")

// RemoteResumeStore persists rotating hashed resume tokens for paired remote
// devices on stable HTTPS origins (Named Tunnel or trusted private origin).
// Raw bearer cookies are never persisted.
type RemoteResumeStore interface {
	CreateRemoteResumeGrant(ctx context.Context, grant store.RemoteResumeGrant) error
	ConsumeAndRotateRemoteResumeGrant(ctx context.Context, oldTokenHash, newTokenHash, host string, now, newExpiresAt int64) (store.RemoteResumeGrant, error)
	RevokeRemoteResumeGrantsByDevice(ctx context.Context, deviceID string, now int64) error
	RevokeRemoteResumeGrantsByConnectDevice(ctx context.Context, connectDeviceID string, now int64) error
}

func defaultRemoteResumeStore() RemoteResumeStore {
	core := nexus.Default()
	if core == nil {
		return nil
	}
	st := core.Store()
	if st == nil {
		return nil
	}
	return st
}

func (s *Server) remoteResumeStore() RemoteResumeStore {
	if s != nil && s.remoteResume != nil {
		return s.remoteResume
	}
	return defaultRemoteResumeStore()
}

func hashResumeToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func generateOpaqueHex(bytesLen int) (string, error) {
	buf := make([]byte, bytesLen)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// isStableRemoteOriginHost reports whether host is a non-loopback, non-ephemeral
// HTTPS origin eligible for rotating remote resume grants.
func isStableRemoteOriginHost(host string) bool {
	normalized := strings.ToLower(strings.TrimSpace(normalizePairingHost(host)))
	if normalized == "" || isLoopbackHost(normalized) || strings.HasSuffix(normalized, ".localhost") {
		return false
	}
	if strings.HasSuffix(normalized, ".trycloudflare.com") {
		return false
	}
	if named, _, ok := ResolveNamedTunnelConfig(); ok && strings.EqualFold(strings.TrimSpace(named.Hostname), normalized) {
		return true
	}
	return originpolicy.IsTrustedRemoteHost(normalized)
}

func setRemoteResumeCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     remoteResumeCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
		Expires:  expiresAt,
		MaxAge:   maxAge,
	})
}

// verifiedHTTPSRequest proves that a resume bearer can only be delivered over
// TLS. The application may sit behind a local TLS-terminating tunnel/proxy; in
// that case, accept only a loopback peer and an exact, trusted HTTPS Origin.
// Origin alone is not transport proof because arbitrary HTTP clients can forge
// it, and forwarded-proto headers are intentionally ignored.
func verifiedHTTPSRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	if !clientIsLoopback(r) {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" ||
		u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return originpolicy.Validate(r.Host, origin)
}

func clearRemoteResumeCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     remoteResumeCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
	})
}

func (s *Server) maybeIssueRemoteResumeGrant(w http.ResponseWriter, r *http.Request, sess *Session) {
	if s == nil || sess == nil || !sess.Remote || sess.DeviceID == "" {
		return
	}
	if !verifiedHTTPSRequest(r) {
		return
	}
	host := normalizePairingHost(r.Host)
	if !isStableRemoteOriginHost(host) {
		return
	}
	resumeStore := s.remoteResumeStore()
	if resumeStore == nil {
		return
	}
	grantID, err := generateOpaqueHex(16)
	if err != nil {
		return
	}
	token, err := generateOpaqueHex(32)
	if err != nil {
		return
	}
	now := time.Now().UTC()
	expiresAt := now.Add(remoteResumeTTL)
	err = resumeStore.CreateRemoteResumeGrant(r.Context(), store.RemoteResumeGrant{
		GrantID:         grantID,
		TokenHash:       hashResumeToken(token),
		Host:            host,
		Role:            sessionRole(sess),
		DeviceID:        sess.DeviceID,
		DeviceLabel:     sess.DeviceLabel,
		DeviceKind:      sess.DeviceKind,
		ConnectDeviceID: sess.ConnectDeviceID,
		CreatedAt:       now.Unix(),
		LastUsedAt:      now.Unix(),
		ExpiresAt:       expiresAt.Unix(),
	})
	if err != nil {
		return
	}
	setRemoteResumeCookie(w, token, expiresAt)
}

func (s *Server) tryResumeRemoteSession(w http.ResponseWriter, r *http.Request) (*Session, bool) {
	if s == nil || s.auth == nil {
		return nil, false
	}
	if !verifiedHTTPSRequest(r) {
		return nil, false
	}
	cookie, err := r.Cookie(remoteResumeCookieName)
	if err != nil || cookie == nil || strings.TrimSpace(cookie.Value) == "" {
		return nil, false
	}
	host := normalizePairingHost(r.Host)
	if !isStableRemoteOriginHost(host) {
		return nil, false
	}
	resumeStore := s.remoteResumeStore()
	if resumeStore == nil {
		return nil, false
	}
	newToken, err := generateOpaqueHex(32)
	if err != nil {
		return nil, false
	}
	now := time.Now().UTC()
	newExpires := now.Add(remoteResumeTTL)
	grant, err := resumeStore.ConsumeAndRotateRemoteResumeGrant(
		r.Context(),
		hashResumeToken(strings.TrimSpace(cookie.Value)),
		hashResumeToken(newToken),
		host,
		now.Unix(),
		newExpires.Unix(),
	)
	if err != nil {
		clearRemoteResumeCookie(w)
		return nil, false
	}
	sess, err := s.auth.CreateResumedRemoteSession(grant.Role, grant.DeviceID, grant.DeviceLabel, grant.DeviceKind, grant.ConnectDeviceID)
	if err != nil || sess == nil {
		clearRemoteResumeCookie(w)
		return nil, false
	}
	setRemoteResumeCookie(w, newToken, newExpires)
	s.setAuthenticatedSessionCookie(w, r, sess)
	return sess, true
}

func (s *Server) revokeRemoteResumeByDevice(ctx context.Context, deviceID string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return nil
	}
	if store := s.remoteResumeStore(); store != nil {
		if err := store.RevokeRemoteResumeGrantsByDevice(ctx, deviceID, time.Now().UTC().Unix()); err != nil {
			return fmt.Errorf("revoke remote resume grants for device: %w", err)
		}
	}
	return nil
}

func (s *Server) revokeRemoteResumeByConnectDevice(ctx context.Context, connectDeviceID string) error {
	connectDeviceID = strings.TrimSpace(connectDeviceID)
	if connectDeviceID == "" {
		return nil
	}
	if store := s.remoteResumeStore(); store != nil {
		if err := store.RevokeRemoteResumeGrantsByConnectDevice(ctx, connectDeviceID, time.Now().UTC().Unix()); err != nil {
			return fmt.Errorf("revoke remote resume grants for Remote Connect device: %w", err)
		}
	}
	return nil
}
