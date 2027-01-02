//go:build windows

package nexus

import (
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/IAPro-Community/nexus/internal/profile"
)

// Another process holding the account record or the quota file for an instant
// is not a change of evidence.
func TestQuotaEvidenceSurvivesAFileInUse(t *testing.T) {
	root := monitoringSelectionEnv(t)
	seedMonitoringSelectionProfile(t, "codex", "source", 0)
	scope, err := profile.AccountScope("codex", "source", "acc-source")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"account-scope.json", "usage.json"} {
		t.Run(name, func(t *testing.T) {
			path, err := windows.UTF16PtrFromString(filepath.Join(root, "profiles", "codex", "source", name))
			if err != nil {
				t.Fatal(err)
			}
			// Share mode 0 refuses every other open until the handle is closed.
			handle, err := windows.CreateFile(path, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				t.Fatal(err)
			}
			released := make(chan struct{})
			go func() {
				defer close(released)
				time.Sleep(10 * time.Millisecond)
				_ = windows.CloseHandle(handle)
			}()
			gap := quotaEvidenceGap(scope, "codex", "source", quotaEvidenceZeroTolerance, time.Now())
			<-released
			if gap != "" {
				t.Fatalf("exhausted quota was not confirmed: %s", gap)
			}
		})
	}
}
