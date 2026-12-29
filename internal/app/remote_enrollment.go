package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/entitlement"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// localEnrollment is intentionally offline. Only the public enrollment DTO
// is returned. Missing sequence state for an existing key is never recreated.
func localEnrollment(ctx context.Context, vault remoteconnect.IdentityVault, st *store.Store, create bool) (remoteconnect.PublicEnrollment, error) {
	var empty remoteconnect.PublicEnrollment
	if st == nil {
		return empty, errors.New("remote connect database unavailable")
	}
	sequences, err := st.RemoteConnectSequences()
	if err != nil {
		return empty, err
	}
	identity, err := remoteconnect.LoadIdentity(ctx, vault)
	created := false
	if errors.Is(err, remoteconnect.ErrIdentityMissing) && create {
		identity, err = remoteconnect.ProvisionIdentity(ctx, vault)
		created = err == nil
	}
	if err != nil {
		return empty, err
	}
	enrollment, err := identity.Enrollment()
	if err != nil {
		return empty, err
	}
	if created {
		// Vault creation is the durable half of an explicit owner action. If
		// cancellation races after the OS credential store confirms its commit,
		// finish the matching sequence registration under a short fresh deadline
		// so this installation cannot be stranded with an enrolled key but no
		// high-water mark.
		registerCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := sequences.RegisterNewIdentity(registerCtx, enrollment.HostID); err != nil {
			return empty, errors.New("identity created but local sequence registration failed; administrative recovery required")
		}
	}
	verifyCtx := ctx
	if created {
		var cancel context.CancelFunc
		verifyCtx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
	}
	var registered int
	if err := st.DB().QueryRowContext(verifyCtx, "SELECT EXISTS(SELECT 1 FROM remoteconnect_sequences WHERE host_id = ?)", enrollment.HostID).Scan(&registered); err != nil || registered != 1 {
		return empty, errors.New("identity sequence unavailable; administrative recovery required")
	}
	return enrollment, nil
}

// remoteEnrollmentCmd is a local owner operation, never a remote API.
// The caller is the OS account controlling the Nexus installation.
func remoteEnrollmentCmd(args []string, output io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s tunnel provision|identity|seal-headless|unseal-remove", progName())
	}
	switch args[0] {
	case "seal-headless":
		return remoteSealHeadlessCmd(args[1:], output)
	case "unseal-remove":
		return remoteUnsealRemoveCmd(args[1:], output)
	case "provision", "identity":
		if len(args) != 1 {
			return fmt.Errorf("usage: %s tunnel provision|identity|seal-headless|unseal-remove", progName())
		}
	default:
		return fmt.Errorf("usage: %s tunnel provision|identity|seal-headless|unseal-remove", progName())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	core := nexus.Default()
	if err := core.RequireCapability(ctx, entitlement.CapRemoteAccess); err != nil {
		return errors.New("remote access entitlement denied")
	}
	dataDir, err := config.DataDir()
	if err != nil {
		return errors.New("remote connect data directory unavailable")
	}
	vault, err := newRemoteEnrollmentVault(dataDir)
	if err != nil {
		return err
	}
	enrollment, err := localEnrollment(ctx, vault, core.Store(), args[0] == "provision")
	if err != nil {
		return err
	}
	// This JSON is deliberately safe to hand to the registry administrator.
	// It does not contain a private key or a publisher bearer token.
	enc := json.NewEncoder(output)
	enc.SetIndent("", "  ")
	return enc.Encode(enrollment)
}

func remoteSealHeadlessCmd(args []string, output io.Writer) error {
	fs := flag.NewFlagSet("tunnel seal-headless", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	keyFile := fs.String("key-file", "", "optional path for the 0600 key file")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("invalid seal-headless option: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	dataDir, err := config.DataDir()
	if err != nil {
		return errors.New("remote connect data directory unavailable")
	}
	vault, err := newRemoteEnrollmentVault(dataDir)
	if err != nil {
		return err
	}
	payload, err := vault.Load(ctx)
	if err != nil {
		return fmt.Errorf("load enrolled identity from OS keyring (run '%s tunnel provision' first): %w", progName(), err)
	}
	defer clear(payload)
	sealedPath, err := security.SealHeadlessRemoteIdentity(ctx, dataDir, payload, *keyFile)
	if err != nil {
		return fmt.Errorf("seal headless identity: %w", err)
	}
	if *jsonOut {
		enc := json.NewEncoder(output)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"sealed": true, "path": sealedPath})
	}
	fmt.Fprintf(output, "✓ Headless Remote Connect identity sealed at %s (mode 0600).\n", sealedPath)
	return nil
}

func remoteUnsealRemoveCmd(args []string, output io.Writer) error {
	fs := flag.NewFlagSet("tunnel unseal-remove", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("invalid unseal-remove option: %w", err)
	}
	dataDir, err := config.DataDir()
	if err != nil {
		return errors.New("remote connect data directory unavailable")
	}
	if err := security.RemoveSealedHeadlessRemoteIdentity(dataDir); err != nil {
		return err
	}
	if *jsonOut {
		enc := json.NewEncoder(output)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"sealed": false})
	}
	fmt.Fprintln(output, "✓ Headless sealed identity removed.")
	return nil
}
