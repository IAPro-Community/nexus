package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type enrollmentTestVault struct {
	payload []byte
	cancel  context.CancelFunc
}

func (v *enrollmentTestVault) Load(context.Context) ([]byte, error) {
	if v.payload == nil {
		return nil, remoteconnect.ErrIdentityMissing
	}
	return append([]byte(nil), v.payload...), nil
}

func (v *enrollmentTestVault) Create(_ context.Context, payload []byte) error {
	if v.payload != nil {
		return remoteconnect.ErrIdentityExists
	}
	v.payload = append([]byte(nil), payload...)
	if v.cancel != nil {
		v.cancel()
	}
	return nil
}

func TestLocalRemoteEnrollment(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	vault := &enrollmentTestVault{}
	if _, err := localEnrollment(ctx, vault, st, false); !errors.Is(err, remoteconnect.ErrIdentityMissing) {
		t.Fatal("inspection unexpectedly provisioned an identity")
	}
	enrollment, err := localEnrollment(ctx, vault, st, true)
	if err != nil {
		t.Fatal(err)
	}
	if repeated, err := localEnrollment(ctx, vault, st, true); err != nil || repeated != enrollment {
		t.Fatal("repeated provisioning changed the identity")
	}
	sequences, err := st.RemoteConnectSequences()
	if err != nil {
		t.Fatal(err)
	}
	if sequence, err := sequences.NextSequence(ctx, enrollment.HostID); err != nil || sequence != 1 {
		t.Fatalf("initial sequence: %d, %v", sequence, err)
	}
	if _, err := localEnrollment(ctx, vault, st, true); err != nil {
		t.Fatal(err)
	}
	if sequence, err := sequences.NextSequence(ctx, enrollment.HostID); err != nil || sequence != 2 {
		t.Fatalf("repeated provisioning reset sequence: %d, %v", sequence, err)
	}
	// Simulate an inconsistent backup/restore. Never register the old
	// key again with a reset sequence, even after an explicit provision.
	if _, err := st.DB().ExecContext(ctx, "DELETE FROM remoteconnect_sequences WHERE host_id = ?", enrollment.HostID); err != nil {
		t.Fatal(err)
	}
	if _, err := localEnrollment(ctx, vault, st, true); err == nil {
		t.Fatal("missing sequence was silently recreated")
	}
	if _, err := sequences.NextSequence(ctx, enrollment.HostID); err == nil {
		t.Fatal("sequence unexpectedly exists after failed recovery")
	}
}

func TestLocalRemoteEnrollmentRegistersSequenceAfterCommitCancellation(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx, cancel := context.WithCancel(context.Background())
	vault := &enrollmentTestVault{cancel: cancel}
	enrollment, err := localEnrollment(ctx, vault, st, true)
	if err != nil {
		t.Fatalf("confirmed vault creation should finish sequence registration: %v", err)
	}
	sequences, err := st.RemoteConnectSequences()
	if err != nil {
		t.Fatal(err)
	}
	if sequence, err := sequences.NextSequence(context.Background(), enrollment.HostID); err != nil || sequence != 1 {
		t.Fatalf("registered sequence after cancellation: %d, %v", sequence, err)
	}
}
