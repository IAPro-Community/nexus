//go:build linux || darwin

package security

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

const (
	remoteIdentityKeyringService = "com.iapro.nexus.remoteconnect.identity.v1"
	remoteIdentityMaxBytes       = 64 * 1024
	remoteVaultReconcileTimeout  = 5 * time.Second
)

type nativeRemoteIdentityVault struct {
	dataDir string
}

type remoteVaultRequest struct {
	Operation string `json:"operation"`
	DataDir   string `json:"data_dir"`
	Payload   []byte `json:"payload,omitempty"`
}

type remoteVaultResponse struct {
	Status  string `json:"status"`
	Payload []byte `json:"payload,omitempty"`
}

type identityKeyring interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte) error
	Close() error
}

type remoteVaultOpener func(string) (identityKeyring, error)
type remoteVaultLocker func(context.Context, string) (func(), error)

// NewSystemRemoteIdentityVault uses the user's native credential store on
// Linux and macOS. It does not fall back to a file or SQLite.
func NewSystemRemoteIdentityVault(dataDir string) (remoteconnect.IdentityVault, error) {
	if !filepath.IsAbs(dataDir) {
		return nil, remoteconnect.ErrIdentityVault
	}
	cleanDir, err := filepath.EvalSymlinks(filepath.Clean(dataDir))
	if err != nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	return &nativeRemoteIdentityVault{dataDir: cleanDir}, nil
}

func (v *nativeRemoteIdentityVault) Load(ctx context.Context) ([]byte, error) {
	if ctx == nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	response := runRemoteVaultOperation(ctx, remoteVaultRequest{Operation: "load", DataDir: v.dataDir}, openNativeIdentityKeyring, lockNativeIdentityVault)
	if ctx.Err() != nil {
		clear(response.Payload)
		return nil, ctx.Err()
	}
	if response.Status == "error" {
		return nil, remoteconnect.ErrIdentityVault
	}
	switch response.Status {
	case "missing":
		return nil, remoteconnect.ErrIdentityMissing
	case "ok":
		if len(response.Payload) == 0 || len(response.Payload) > remoteIdentityMaxBytes {
			clear(response.Payload)
			return nil, remoteconnect.ErrIdentityVault
		}
		return response.Payload, nil
	default:
		return nil, remoteconnect.ErrIdentityVault
	}
}

func (v *nativeRemoteIdentityVault) Create(ctx context.Context, payload []byte) error {
	if ctx == nil || len(payload) == 0 || len(payload) > remoteIdentityMaxBytes {
		return remoteconnect.ErrIdentityVault
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return createRemoteIdentity(ctx, v.dataDir, payload, openNativeIdentityKeyring, lockNativeIdentityVault)
}

func createRemoteIdentity(ctx context.Context, dataDir string, payload []byte, open remoteVaultOpener, lock remoteVaultLocker) error {
	response := runRemoteVaultOperation(ctx, remoteVaultRequest{Operation: "create", DataDir: dataDir, Payload: payload}, open, lock)
	if response.Status == "ok" {
		return nil
	}
	if response.Status == "exists" {
		return remoteconnect.ErrIdentityExists
	}
	if response.Status != "uncertain" {
		return remoteconnect.ErrIdentityVault
	}

	// A native keyring may commit immediately before cancellation. Re-read under
	// a fresh bounded context; only an exact match confirms
	// durable creation. Never retry a write after ambiguity.
	reconcileCtx, cancel := context.WithTimeout(context.Background(), remoteVaultReconcileTimeout)
	defer cancel()
	reconciled := runRemoteVaultOperation(reconcileCtx, remoteVaultRequest{Operation: "load", DataDir: dataDir}, open, lock)
	defer clear(reconciled.Payload)
	if reconciled.Status == "ok" && bytes.Equal(reconciled.Payload, payload) {
		return nil
	}
	return remoteconnect.ErrIdentityVault
}

func runRemoteVaultOperation(ctx context.Context, request remoteVaultRequest, open remoteVaultOpener, lock remoteVaultLocker) remoteVaultResponse {
	if ctx == nil || open == nil || lock == nil || !filepath.IsAbs(request.DataDir) || filepath.Clean(request.DataDir) != request.DataDir {
		return remoteVaultResponse{Status: "error"}
	}
	sum := sha256.Sum256([]byte(request.DataDir))
	account := hex.EncodeToString(sum[:])
	switch request.Operation {
	case "load":
		store, err := open(remoteIdentityKeyringService)
		if err != nil || store == nil {
			if store != nil {
				// A partially opened store must not leak when open reports an
				// error alongside a usable handle.
				_ = store.Close()
			}
			return remoteVaultResponse{Status: "error"}
		}
		defer store.Close()
		payload, err := store.Get(ctx, account)
		if err != nil {
			if nativeRemoteKeyringMissing(err) {
				return remoteVaultResponse{Status: "missing"}
			}
			return remoteVaultResponse{Status: "error"}
		}
		if len(payload) == 0 || len(payload) > remoteIdentityMaxBytes {
			clear(payload)
			return remoteVaultResponse{Status: "error"}
		}
		return remoteVaultResponse{Status: "ok", Payload: payload}
	case "create":
		if len(request.Payload) == 0 || len(request.Payload) > remoteIdentityMaxBytes {
			return remoteVaultResponse{Status: "error"}
		}
		unlock, err := lock(ctx, request.DataDir)
		if err != nil {
			return remoteVaultResponse{Status: "error"}
		}
		defer unlock()
		store, err := open(remoteIdentityKeyringService)
		if err != nil || store == nil {
			if store != nil {
				_ = store.Close()
			}
			return remoteVaultResponse{Status: "error"}
		}
		defer store.Close()
		existing, err := store.Get(ctx, account)
		if err == nil {
			clear(existing)
			return remoteVaultResponse{Status: "exists"}
		}
		if !nativeRemoteKeyringMissing(err) || ctx.Err() != nil {
			return remoteVaultResponse{Status: "error"}
		}
		if err := store.Set(ctx, account, request.Payload); errors.Is(err, remoteconnect.ErrIdentityExists) {
			return remoteVaultResponse{Status: "exists"}
		} else if err != nil || ctx.Err() != nil {
			return remoteVaultResponse{Status: "uncertain"}
		}
		return remoteVaultResponse{Status: "ok"}
	default:
		return remoteVaultResponse{Status: "error"}
	}
}
