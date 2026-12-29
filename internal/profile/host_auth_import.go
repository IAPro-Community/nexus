package profile

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	coreprovider "github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/agy"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/cursor"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/opencode"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/zcode"
)

const (
	HostSessionImported             = "IMPORTED"
	HostSessionAlreadyAuthenticated = "ALREADY_AUTHENTICATED"
	HostSessionNoSource             = "NO_SESSION"
	HostSessionLoginRequired        = "LOGIN_REQUIRED"
	HostSessionUnsupported          = "UNSUPPORTED"
	HostSessionFailed               = "FAILED"
	HostSessionNotInstalled         = "NOT_INSTALLED"
)

// HostSessionImportResult contains only profile metadata and a stable status;
// it never includes account identity or credential material.
type HostSessionImportResult struct {
	Provider string `json:"provider"`
	Profile  string `json:"profile,omitempty"`
	Status   string `json:"status"`
}

var hostSessionImportMu sync.Mutex

// ImportHostSessions attempts to import file-backed sessions for every
// installed provider that implements HostAuthImporter. It registers profiles
// only when a valid host session is actually available.
func ImportHostSessions(ctx context.Context) ([]HostSessionImportResult, error) {
	hostSessionImportMu.Lock()
	defer hostSessionImportMu.Unlock()

	profiles, err := List()
	if err != nil {
		return nil, err
	}
	coreProviders := Registry().List()
	results := make([]HostSessionImportResult, 0, len(coreProviders))
	for _, adapter := range coreProviders {
		result, updatedProfiles := importHostSession(ctx, adapter, profiles)
		results = append(results, result)
		profiles = updatedProfiles
	}
	return results, nil
}

func importHostSession(
	ctx context.Context,
	adapter coreprovider.Provider,
	profiles []model.Profile,
) (HostSessionImportResult, []model.Profile) {
	providerID := string(adapter.ID())
	result := HostSessionImportResult{Provider: providerID}

	providerCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	detection := adapter.Detect(providerCtx)
	if !detection.Installed {
		result.Status = HostSessionNotInstalled
		return result, profiles
	}

	authProvider, canInspect := adapter.(coreprovider.AuthProvider)
	if !canInspect {
		result.Status = HostSessionUnsupported
		return result, profiles
	}

	existing := make([]model.Profile, 0)
	for _, candidate := range profiles {
		if candidate.Provider == providerID && !candidate.Disabled {
			if authProvider.InspectAuth(providerCtx, candidate).Authenticated {
				result.Profile = candidate.Name
				result.Status = HostSessionAlreadyAuthenticated
				return result, profiles
			}
			existing = append(existing, candidate)
		}
	}

	// Per security policy (D3 / P0-02), automatic copying of raw host
	// credential files into isolated profiles is disabled. Users must
	// authenticate explicitly inside each profile.
	if len(existing) > 0 {
		result.Profile = existing[0].Name
	}
	result.Status = HostSessionLoginRequired
	return result, profiles
}

// DetectHostAuth checks if an active authentication session exists on the host
// machine for the given provider without modifying any profile or revealing secrets.
func DetectHostAuth(ctx context.Context, providerID string) (model.HostAuthDetection, bool) {
	var adapter coreprovider.Provider
	switch strings.ToLower(providerID) {
	case "claude":
		adapter = claude.New()
	case "codex":
		adapter = codex.New()
	case "agy":
		adapter = agy.New()
	case "opencode":
		adapter = opencode.New()
	case "cursor":
		adapter = cursor.New()
	case "zcode":
		adapter = zcode.New()
	default:
		return model.HostAuthDetection{}, false
	}

	if detector, ok := adapter.(coreprovider.HostAuthDetector); ok {
		return detector.DetectHostAuth(ctx)
	}
	return model.HostAuthDetection{}, false
}

// DetectAllHostAuth inspects all registered native providers and returns all host detections.
func DetectAllHostAuth(ctx context.Context) []model.HostAuthDetection {
	providers := []coreprovider.Provider{
		codex.New(), claude.New(), agy.New(), opencode.New(), cursor.New(), zcode.New(),
	}
	var detections []model.HostAuthDetection
	for _, p := range providers {
		detResult := p.Detect(ctx)
		det := model.HostAuthDetection{
			Provider:  string(p.ID()),
			Installed: detResult.Installed,
		}
		if detector, ok := p.(coreprovider.HostAuthDetector); ok {
			if hDet, found := detector.DetectHostAuth(ctx); found {
				det = hDet
			}
		}
		if det.Installed || det.Available {
			detections = append(detections, det)
		}
	}
	return detections
}
