package web

import (
	"context"
	"net/http"
	"os"
	stdruntime "runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/desktopcmd"
	"github.com/IAPro-Community/nexus/internal/doctor"
	"github.com/IAPro-Community/nexus/internal/nexus"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
	"github.com/IAPro-Community/nexus/internal/update"
	"github.com/IAPro-Community/nexus/internal/voice"
)

// NexusHandler serves the Nexus product API (projects, agents, generations,
// lineage, layouts) on top of the shared control core.
type NexusHandler struct {
	desktopBridge         desktopcmd.Bridge
	nexPendingRequests    sync.Map // [project, conversation] -> active request ID, or "" for mutations
	maestroReviews        maestroReviews
	askRunning            sync.Map // request IDs being handled right now
	chatProgress          sync.Map // run ID -> what a running turn printed
	auth                  *AuthManager
	nexus                 *nexus.Nexus
	drivers               *driver.Registry
	resources             *nexus.ResourceApplicationService
	projects              *nexus.ProjectApplicationService
	toolImport            *nexus.ToolImportService
	agents                *nexus.AgentApplicationService
	plans                 *nexus.PlanApplicationService
	composer              *nexus.ComposerApplicationService
	runs                  *nexus.RunApplicationService
	comparisons           *nexus.ComparisonApplicationService
	comparisonCampaigns   *nexus.ComparisonCampaignApplicationService
	hud                   *nexus.HUDApplicationService
	modelWatch            *nexus.ModelCatalogWatchService
	nexEvents             *nexus.NexEventStream
	nexMemory             *nexus.NexPersonalMemoryStore
	nexActions            *nexus.NexActionService
	nexModelLimiter       nexAssistantModelLimiter
	nexCosts              nexCostConfirmations
	nexWriting            nexWritingApprovals
	voice                 *voice.Service
	hostFilesystemEnabled bool
	// remoteExposure reports whether this server is reachable beyond the
	// machine (active tunnel or configured remote origin). A loopback bind
	// behind a tunnel is still remote for host-wide filesystem actions.
	remoteExposure        func() bool
	managerInternal       bool
	managerResourceCache  managerResourceCache
	systemUpdatesMu       sync.Mutex
	systemUpdatesCachedAt time.Time
	systemUpdatesCache    map[string]any
	// workspaceChatCancels holds the *chatExecution of every in-flight
	// workspace chat run and team in this process, keyed by run id or
	// "promotion:"+id. The delegated turn runs in the background, so the HTTP
	// endpoints need a way to stop it and to know that it ended.
	workspaceChatCancels sync.Map
	// workspaceChatStopping refuses new turns while the server shuts down.
	workspaceChatStopping atomic.Bool
}

// checkNexusUpdate is injectable so Web API tests never depend on the remote
// update registry. Production uses the same signed-manifest Update Service as
// the CLI and Desktop surfaces.
var checkNexusUpdate = func(ctx context.Context) (*update.CheckResult, error) {
	execPath, _ := os.Executable()
	service := update.NewService(update.ServiceConfig{
		CurrentVer: buildinfo.Version,
		ExecPath:   execPath,
	})
	return service.Check(ctx)
}

// Beta installations also check for a newer signed stable release when the
// beta channel has no newer version. Stable is never silently installed.
var checkNexusStableUpdate = func(ctx context.Context) (*update.CheckResult, error) {
	execPath, _ := os.Executable()
	service := update.NewService(update.ServiceConfig{
		CurrentVer: buildinfo.Version,
		Channel:    "stable",
		ExecPath:   execPath,
	})
	return service.Check(ctx)
}

// handleSystemDoctor exposes the same read-only diagnostic report used by the
// CLI. The Web layer does not probe or mutate a second set of state.
func (h *NexusHandler) handleSystemDoctor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	detections := make(map[string]model.DetectionResult)
	for _, providerDriver := range h.controlDrivers().List() {
		if providerDriver.ProviderID() == "fake" {
			continue
		}
		detection, _ := providerDriver.Detect(r.Context())
		detections[providerDriver.ProviderID()] = detection
	}
	report := doctor.BuildReport(buildinfo.Version, detections, nexusruntime.DefaultCredentialIsolator().Capability())
	// Keep the response shape stable and make the runtime platform explicit for
	// clients rendering remediation guidance.
	if report.OS == "" {
		report.OS = stdruntime.GOOS
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *NexusHandler) controlDrivers() *driver.Registry {
	if h != nil && h.drivers != nil {
		return h.drivers
	}
	return driver.DefaultRegistry()
}

func NewNexusHandler(auth *AuthManager) *NexusHandler {
	n := nexus.Default()
	// Wire runtime change notifications to the terminal broker (Gate 4).
	broker := DefaultBroker()
	n.SetRuntimeObservers(
		broker.NotifyRuntimeChanged,
		broker.NotifyAgentState,
		broker.NotifyContinuity,
	)
	runs := nexus.NewRunApplicationService(n)
	projects := nexus.NewProjectApplicationService(n)
	return &NexusHandler{
		auth:                  auth,
		nexus:                 n,
		drivers:               driver.DefaultRegistry(),
		resources:             nexus.NewResourceApplicationService(n),
		projects:              projects,
		toolImport:            nexus.NewToolImportService(n, projects, rejectSensitiveProjectPath),
		agents:                nexus.NewAgentApplicationService(n),
		plans:                 nexus.NewPlanApplicationService(n),
		composer:              nexus.NewComposerApplicationService(n),
		runs:                  runs,
		comparisons:           nexus.NewComparisonApplicationService(n),
		comparisonCampaigns:   nexus.NewComparisonCampaignApplicationService(n, runs),
		hud:                   nexus.NewHUDApplicationService(n),
		modelWatch:            nexus.NewModelCatalogWatchService(""),
		nexEvents:             nexus.NewNexEventStream(256),
		nexMemory:             nexus.NewNexPersonalMemoryStore(""),
		nexActions:            nexus.NewNexActionService(""),
		voice:                 voice.NewService(),
		hostFilesystemEnabled: true,
	}
}

func (h *NexusHandler) setHostFilesystemEnabled(enabled bool) {
	h.hostFilesystemEnabled = enabled
}

// setRemoteExposureProbe lets the server veto host-wide filesystem actions
// while a tunnel or remote origin makes the loopback API reachable remotely.
func (h *NexusHandler) setRemoteExposureProbe(probe func() bool) {
	h.remoteExposure = probe
}

// hostFilesystemAllowed reports whether host-wide filesystem operations are
// available to this request. Local bind is necessary but not sufficient: with
// an active tunnel or a configured remote origin the same loopback API is a
// remote file browser.
func (h *NexusHandler) hostFilesystemAllowed() bool {
	if !h.hostFilesystemEnabled {
		return false
	}
	return h.remoteExposure == nil || !h.remoteExposure()
}

// projectRegistrationAllowed also admits the owner's own browser while a
// tunnel is active: a direct loopback request with a local session. Anything
// proxied or paired remotely keeps the hostFilesystemAllowed restriction, so
// a phone can never register or browse host paths.
func (h *NexusHandler) projectRegistrationAllowed(r *http.Request) bool {
	if h.hostFilesystemAllowed() {
		return true
	}
	if !h.hostFilesystemEnabled || h.auth == nil || !h.auth.directLocalRequest(r) {
		return false
	}
	sess := h.auth.AuthenticateRequest(r)
	return sess != nil && !sess.Remote
}
