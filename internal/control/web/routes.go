package web

import (
	"context"
	"net/http"
	"runtime"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/desktopcmd"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

// routeDependencies keeps route composition explicit while allowing Server to
// remain responsible only for listener and middleware lifecycle.
type routeDependencies struct {
	server       *Server
	api          *APIHandler
	nexusHandler *NexusHandler
}

// Older Cores ignore conversation_id on the original routes. Separate paths
// prevent a named write or delete from touching the default history on downgrade.
const (
	nexNamedAssistantPath    = "/api/v1/nex/threads/assistant"
	nexNamedConversationPath = "/api/v1/nex/threads/conversation"
)

// registerRoutes composes the versioned API from cohesive route groups. The
// handlers remain in their existing packages and contracts; this boundary only
// owns transport registration and middleware placement.
func registerRoutes(mux *http.ServeMux, deps routeDependencies) {
	// The Web Push watcher follows the same attention projection the UI reads,
	// so a notification can never invent a pending item the user cannot see.
	if deps.server != nil && deps.nexusHandler != nil {
		h := deps.nexusHandler
		deps.server.attentionSource = func(ctx context.Context) (*runner.AttentionGroup, error) {
			return h.runs.AttentionFiltered(ctx, runner.AttentionFilter{})
		}
	}
	if deps.server != nil && deps.api != nil && deps.api.runtimes != nil {
		runtimes := deps.api.runtimes
		deps.server.runtimeAttention = func(ctx context.Context) ([]registry.RuntimeSession, error) {
			all, err := runtimes.List(ctx)
			if err != nil {
				return nil, err
			}
			return namedPendingAgents(nexus.OpenedInNexus(all)), nil
		}
		deps.server.answerAttention = runtimes.RespondToAttention
		deps.server.runtimeFinished = func(ctx context.Context) ([]nexus.FinishedRuntime, error) {
			all, err := runtimes.List(ctx)
			if err != nil {
				return nil, err
			}
			finished := nexus.DefaultAgentFinishWatcher().Observe(all, time.Now())
			for i := range finished {
				finished[i].Session = withAgentName(finished[i].Session)
			}
			return finished, nil
		}
		deps.server.runtimeEnded = func(ctx context.Context) ([]nexus.FinishedRuntime, error) {
			all, err := runtimes.List(ctx)
			if err != nil {
				return nil, err
			}
			watcher, now := nexus.DefaultAgentFinishWatcher(), time.Now()
			watcher.Observe(all, now)
			ended := watcher.Ended(now)
			for i := range ended {
				ended[i].Session = withAgentName(ended[i].Session)
			}
			return ended, nil
		}
		if h := deps.nexusHandler; h != nil && h.hud != nil {
			deps.server.accountsInUse = func(ctx context.Context) ([]nexus.HUDProvider, error) {
				all, err := runtimes.List(ctx)
				if err != nil {
					return nil, err
				}
				state, err := h.hud.State(ctx, "")
				if err != nil {
					return nil, err
				}
				return accountsOf(nexus.OpenedInNexus(all), state.Providers), nil
			}
		}
	}
	registerControlRoutes(mux, deps)
	registerNexusRoutes(mux, deps)
	registerMaestroRoutes(mux, deps)
	registerPlanningRoutes(mux, deps)
	registerMissionRoutes(mux, deps)
	registerSystemRoutes(mux, deps)
	registerFilesystemRoutes(mux, deps)
	registerTunnelRoutes(mux, deps)
	deps.server.registerRemoteConnectStream(mux)
	deps.server.registerRemoteConnectOwnerRoutes(mux)
	registerBrowserRoutes(mux, deps)
}

func registerControlRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, api := deps.server, deps.api
	mux.HandleFunc("/api/v1/health", api.handleHealth)
	mux.HandleFunc("/api/v1/session", s.managerSessionHandler(api.handleSession))
	mux.HandleFunc("/api/v1/auth/bootstrap", s.handleAuthBootstrap)
	mux.HandleFunc("/api/v1/auth/pair", s.handleAuthPair)
	mux.HandleFunc("/api/v1/auth/loopback-reauth", s.handleAuthLoopbackReauth)
	mux.HandleFunc("/api/v1/desktop/bootstrap", s.handleDesktopBootstrap)
	mux.HandleFunc("/api/v1/session/rotate", s.authMiddleware(s.handleSessionRotate))
	mux.HandleFunc("/api/v1/session/logout", s.authMiddleware(s.handleSessionLogout))
	mux.HandleFunc("/api/v1/remote/devices", s.authMiddleware(s.handleRemoteDevices))
	mux.HandleFunc("/api/v1/agents/summary", s.authMiddleware(s.handleAgentSummary))
	mux.HandleFunc("/api/v1/push/state", s.authMiddleware(s.handlePushState))
	mux.HandleFunc("/api/v1/push/waiting", s.authMiddleware(s.handlePushWaiting))
	mux.HandleFunc("/api/v1/push/subscribe", s.authMiddleware(s.handlePushSubscribe))
	mux.HandleFunc("/api/v1/push/unsubscribe", s.authMiddleware(s.handlePushUnsubscribe))
	mux.HandleFunc("/api/v1/push/answer", s.authMiddleware(s.handlePushAnswer))
	mux.HandleFunc("/api/v1/push/test", s.authMiddleware(s.handlePushTest))
	mux.HandleFunc("/api/v1/workspaces", s.authMiddleware(api.handleWorkspaces))
	mux.HandleFunc("/api/v1/runtimes", s.authMiddleware(api.handleRuntimes))
	mux.HandleFunc("/api/v1/runtimes/", s.routeRuntime(deps.nexusHandler))
	mux.HandleFunc("/api/v1/providers", s.authMiddleware(api.handleProviders))
	mux.HandleFunc("/api/v1/providers/", s.authMiddleware(s.requireLocalInstaller(providerInstallHandler(runtime.GOOS,
		func(ctx context.Context, projectID string, opts nexus.ProjectShellOptions) (*registry.RuntimeSession, string, error) {
			return deps.nexusHandler.nexus.StartProjectShellWithOptions(ctx, projectID, opts)
		}))))
	mux.HandleFunc("/api/v1/accounts/preferences", s.authMiddleware(api.handleAccountPreferences))
	mux.HandleFunc("/api/v1/extensions", s.authMiddleware(s.handleExtensions))
	mux.HandleFunc("/api/v1/profiles", s.authMiddleware(api.handleProfiles))
	mux.HandleFunc("/api/v1/profiles/monitoring", s.authMiddleware(deps.nexusHandler.handleProfileMonitoring))
	mux.HandleFunc("/api/v1/profiles/import-host-sessions", s.authMiddleware(api.handleHostSessionImport))
	mux.HandleFunc("/api/v1/profiles/default", s.authMiddleware(api.handleProfileDefault))
	mux.HandleFunc("/api/v1/profiles/logout", s.authMiddleware(api.handleProfileLogout))
	mux.HandleFunc("/api/v1/events", s.authMiddleware(api.handleEvents))
}

func registerNexusRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, h := deps.server, deps.nexusHandler
	mux.HandleFunc("/api/v1/projects", s.authMiddleware(h.handleProjectsList))
	mux.HandleFunc("/api/v1/tool-import", s.authMiddleware(h.handleToolImport))
	mux.HandleFunc("/api/v1/tool-import/conversations", s.authMiddleware(h.handleToolImportConversations))
	mux.HandleFunc("/api/v1/projects/summaries", s.authMiddleware(h.handleProjectSummaries))
	mux.HandleFunc("/api/v1/projects/prune-candidates", s.authMiddleware(h.handleProjectPruneCandidates))
	mux.HandleFunc("/api/v1/projects/", s.routeProject(h))
	mux.HandleFunc("/api/v1/agent-modes", s.authMiddleware(h.handleAgentModes))
	mux.HandleFunc("/api/v1/execution-roles", s.authMiddleware(h.handleExecutionRoles))
	mux.HandleFunc("/api/v1/agent-projections/", s.authMiddleware(h.handleAgentProjections))
	mux.HandleFunc("/api/v1/agents/", s.routeAgent(h))
	mux.HandleFunc("/api/v1/search/directory", s.authMiddleware(h.handleSearchDirectory))
	mux.HandleFunc("/api/v1/resources", s.authMiddleware(h.handleResourcesList))
	mux.HandleFunc("/api/v1/resources/refresh", s.authMiddleware(h.handleResourcesRefresh))
	mux.HandleFunc("/api/v1/resources/select", s.authMiddleware(h.handleResourceSelect))
	mux.HandleFunc("/api/v1/resources/recommend", s.authMiddleware(h.handleResourceRecommend))
	mux.HandleFunc("/api/v1/desktop/commands", s.authMiddleware(h.handleDesktopCommand))
	mux.HandleFunc(desktopcmd.NavigationPath, s.authMiddleware(h.handleDesktopNavigation))
}

func registerMaestroRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, h := deps.server, deps.nexusHandler
	mux.HandleFunc("/api/v1/maestro", s.authMiddleware(h.handleMaestroStatus))
	mux.HandleFunc("/api/v1/maestro/advice", s.authMiddleware(h.handleMaestroAdvice))
	mux.HandleFunc("/api/v1/maestro/verify", s.authMiddleware(h.handleMaestroVerify))
	mux.HandleFunc("/api/v1/maestro/catalog", s.authMiddleware(h.handleMaestroCatalog))
	mux.HandleFunc("/api/v1/maestro/sync/preview", s.authMiddleware(h.handleMaestroSyncPreview))
	mux.HandleFunc("/api/v1/maestro/sync", s.authMiddleware(h.handleMaestroSync))
	mux.HandleFunc("/api/v1/maestro/update", s.authMiddleware(h.handleMaestroUpdate))
}

func registerPlanningRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, h := deps.server, deps.nexusHandler
	mux.HandleFunc("/api/v1/intelligence", s.authMiddleware(h.handleIntelligence))
	mux.HandleFunc("/api/v1/intelligence/probe", s.authMiddleware(h.handleIntelligenceProbe))
	mux.HandleFunc("/api/v1/intelligence/memories", s.authMiddleware(h.handleIntelligenceMemories))
	mux.HandleFunc("/api/v1/intelligence/memories/recall", s.authMiddleware(h.handleIntelligenceMemoryRecall))
	mux.HandleFunc("/api/v1/intelligence/memories/reflect", s.authMiddleware(h.handleIntelligenceMemoryReflect))
	mux.HandleFunc("/api/v1/intelligence/memories/", s.authMiddleware(h.handleIntelligenceMemoryDelete))
	mux.HandleFunc("/api/v1/clarifications/", s.authMiddleware(requireOptionalMutation(featureComposer, h.handleClarification)))
	mux.HandleFunc("/api/v1/composer-sessions/", s.authMiddleware(requireOptionalMutation(featureComposer, h.handleComposerSession)))
	mux.HandleFunc("/api/v1/attachments/", s.authMiddleware(h.handleAttachmentByID))
	mux.HandleFunc("/api/v1/prompt-artifacts/", s.authMiddleware(requireOptionalMutation(featureComposer, h.handlePromptArtifact)))
	mux.HandleFunc("/api/v1/plans/", s.routePlan(h))
}

func registerMissionRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, h := deps.server, deps.nexusHandler
	mux.HandleFunc("/api/v1/runs", s.authMiddleware(requireOptionalMutation(featureMissions, h.handleRunsList)))
	mux.HandleFunc("/api/v1/runs/", s.routeRun(h))
	mux.HandleFunc("/api/v1/comparisons", s.authMiddleware(requireOptionalMutation(featureComparisonLab, h.handleComparisons)))
	mux.HandleFunc("/api/v1/comparisons/", s.authMiddleware(requireOptionalMutation(featureComparisonLab, h.handleComparisonDetail)))
	mux.HandleFunc("/api/v1/comparison-campaigns", s.authMiddleware(requireOptionalMutation(featureComparisonLab, h.handleComparisonCampaigns)))
	mux.HandleFunc("/api/v1/comparison-campaigns/", s.authMiddleware(requireOptionalMutation(featureComparisonLab, h.handleComparisonCampaignDetail)))
	mux.HandleFunc("/api/v1/schedules", s.authMiddleware(h.handleMissionSchedules))
	mux.HandleFunc("/api/v1/attention", s.authMiddleware(h.handleAttentionCenter))
}

func registerSystemRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, h := deps.server, deps.nexusHandler
	mux.HandleFunc("/api/v1/system/info", s.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		host, _ := s.remoteConnectSnapshot()
		deps.api.handleSystemInfoWith(w, r, host != nil)
	}))
	mux.HandleFunc("/api/v1/system/features", s.authMiddleware(handleEffectiveAdvancedFeatures))
	mux.HandleFunc("/api/v1/system/doctor", s.authMiddleware(h.handleSystemDoctor))
	mux.HandleFunc("/api/v1/system/updates", s.authMiddleware(h.handleSystemUpdates))
	mux.HandleFunc("/api/v1/telemetry/stats", s.authMiddleware(h.handleTelemetryStats))
	mux.HandleFunc("/api/v1/telemetry/history", s.authMiddleware(h.handleTelemetryHistory))
	mux.HandleFunc("/api/v1/capacity/resets", s.authMiddleware(s.resetHandler(h)))
	mux.HandleFunc("/api/v1/capacity/status", s.authMiddleware(h.handleCapacityStatus))
	mux.HandleFunc("/api/v1/manager/assignments", s.authMiddleware(h.handleManagerAssignments))
	mux.HandleFunc("/api/v1/manager/metrics", s.authMiddleware(h.handleManagerMetrics))
	mux.HandleFunc("/api/v1/manager/usage", s.authMiddleware(h.handleManagerUsage))
	mux.HandleFunc("/api/v1/manager/history", s.authMiddleware(h.handleManagerHistory))
	mux.HandleFunc("/api/v1/manager/subscriptions", s.authMiddleware(h.handleManagerSubscriptions))
	mux.HandleFunc("/api/v1/manager/subscriptions/link", s.authMiddleware(h.handleManagerSubscriptions))
	mux.HandleFunc("/api/v1/manager/subscriptions/history", s.authMiddleware(h.handleManagerSubscriptions))
	mux.HandleFunc("/api/v1/manager/report", s.authMiddleware(h.handleManagerReport))
	mux.HandleFunc("/api/v1/manager/access", s.authMiddleware(s.handleManagerAccess))
	mux.HandleFunc("/api/v1/capacity/history", s.authMiddleware(h.handleCapacityHistory))
	mux.HandleFunc("/api/v1/capacity/pace.csv", s.authMiddleware(h.handleCapacityPaceCSV))
	mux.HandleFunc("/api/v1/providers/public-status", s.authMiddleware(h.handlePublicServiceStatus))
	mux.HandleFunc("/api/v1/capacity/preferences", s.authMiddleware(h.handleCapacityPreferences))
	mux.HandleFunc("/api/v1/capacity/ack", s.authMiddleware(h.handleCapacityAck))
	mux.HandleFunc("/api/v1/capacity/snooze", s.authMiddleware(h.handleCapacitySnooze))
	mux.HandleFunc("/api/v1/cost/summary", s.authMiddleware(h.handleCostSummary))
	mux.HandleFunc("/api/v1/cost/analytics", s.authMiddleware(h.handleCostAnalytics))
	mux.HandleFunc("/api/v1/cost/observations", s.authMiddleware(h.handleCostObservations))
	// Shared observation reads authorize via the grant itself, not a host
	// session (viewer-only, deny-by-default; see ADR-workspace-sharing-viewer-grants).
	mux.HandleFunc("/api/v1/shared/observations", h.handleSharedObservations)
	mux.HandleFunc("/api/v1/cost/observations.csv", s.authMiddleware(h.handleCostCSV))
	mux.HandleFunc("/api/v1/usage/local", s.authMiddleware(h.handleLocalUsage))
	mux.HandleFunc("/api/v1/cost/external-ccusage", s.authMiddleware(h.handleExternalCCUsage))
	mux.HandleFunc("/api/v1/cost/preferences", s.authMiddleware(h.handleCostPreferences))
	mux.HandleFunc("/api/v1/hud", s.authMiddleware(h.handleHUDState))
	mux.HandleFunc("/api/v1/nex/assistant", s.authMiddleware(h.handleNexAssistant))
	mux.HandleFunc("/api/v1/nex/intelligence/auto-configure", s.authMiddleware(h.handleNexIntelligenceAutoConfigure))
	mux.HandleFunc("/api/v1/nex/conversation", s.authMiddleware(s.requireNexController(h.handleNexConversation)))
	mux.HandleFunc(nexResearchPath, s.authMiddleware(newResearchService(s, h).serve))
	mux.HandleFunc(nexWritingPath, s.authMiddleware(h.handleNexAssistant))
	mux.HandleFunc(nexNamedAssistantPath, s.authMiddleware(h.handleNexAssistant))
	mux.HandleFunc(nexNamedConversationPath, s.authMiddleware(s.requireNexController(h.handleNexConversation)))
	mux.HandleFunc("/api/v1/nex/events", s.authMiddleware(h.handleNexEvents))
	mux.HandleFunc("/api/v1/nex/hub-status", s.authMiddleware(h.handleNexHubStatus))
	mux.HandleFunc("/api/v1/nex/models/watch", s.authMiddleware(h.handleNexModelWatch))
	mux.HandleFunc("/api/v1/nex/memory", s.authMiddleware(s.requireNexController(h.handleNexMemory)))
	mux.HandleFunc("/api/v1/nex/actions", s.authMiddleware(h.handleNexActions))
	mux.HandleFunc("/api/v1/nex/actions/propose", s.authMiddleware(h.handleNexActionPropose))
	mux.HandleFunc("/api/v1/nex/actions/confirm", s.authMiddleware(h.handleNexActionConfirm))
	mux.HandleFunc("/api/v1/voice/settings", s.authMiddleware(requireOptionalFeature(featureVoiceActions, h.handleVoiceSettings)))
	mux.HandleFunc("/api/v1/voice/local", s.authMiddleware(requireOptionalFeature(featureVoiceActions, s.requireLocalInstaller(h.handleVoiceLocal))))
	mux.HandleFunc("/api/v1/voice/transcribe", s.authMiddleware(requireOptionalFeature(featureVoiceActions, h.handleVoiceTranscribe)))
}

func registerFilesystemRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, h := deps.server, deps.nexusHandler
	mux.HandleFunc("/api/v1/fs/browse", s.authMiddleware(h.handleFSBrowse))
	mux.HandleFunc("/api/v1/fs/scan", s.authMiddleware(h.handleFSScan))
	mux.HandleFunc("/api/v1/fs/inspect", s.authMiddleware(h.handleFSInspect))
	mux.HandleFunc("/api/v1/fs/mkdir", s.authMiddleware(h.handleFSMkdir))
}

func registerTunnelRoutes(mux *http.ServeMux, deps routeDependencies) {
	s := deps.server
	mux.HandleFunc("/api/v1/tunnel/status", s.authMiddleware(s.handleTunnelStatus))
	mux.HandleFunc("/api/v1/tunnel/start", s.authMiddleware(s.requireLocalTunnelOwner(s.handleTunnelStart)))
	mux.HandleFunc("/api/v1/tunnel/stop", s.authMiddleware(s.requireLocalTunnelOwner(s.handleTunnelStop)))
	mux.HandleFunc("/api/v1/tunnel/preferences", s.authMiddleware(s.requireLocalTunnelOwner(s.handleTunnelPreferences)))
	mux.HandleFunc("/api/v1/tunnel/named-config", s.authMiddleware(s.requireLocalTunnelOwner(s.handleTunnelNamedConfig)))
	mux.HandleFunc("/api/v1/system/service", s.authMiddleware(s.requireLocalTunnelOwner(s.handleSystemServiceStatus)))
	mux.HandleFunc("/api/v1/tunnel/qr", s.authMiddleware(s.requireLocalTunnelOwner(s.handleTunnelQR)))
	mux.HandleFunc("/api/v1/tunnel/invite", s.authMiddleware(s.requireLocalTunnelOwner(s.handleTunnelQR)))
}

// Browser is a workspace capability, not a second orchestration layer.
func registerBrowserRoutes(mux *http.ServeMux, deps routeDependencies) {
	s := deps.server
	mux.HandleFunc("/api/v1/browser/mcp", s.handleBrowserMCP)
	mux.HandleFunc("/api/v1/browser/sessions", s.authMiddleware(s.handleBrowserSessions))
	mux.HandleFunc("/api/v1/browser/sessions/", s.authMiddleware(browserAdvancedFeatureGate(s.handleBrowserSession)))
}

// registerManagerInternalRoutes composes the deny-by-default surface served
// when --manager-internal is enabled. Only the Manager page, its static
// assets and the Manager session/report/assignment endpoints are mounted;
// bootstrap, pairing, desktop bootstrap, shared observations, Browser MCP,
// health and every Workspace route stay unmounted (404).
func registerManagerInternalRoutes(mux *http.ServeMux, deps routeDependencies) {
	s, api, h := deps.server, deps.api, deps.nexusHandler
	mux.HandleFunc("/api/v1/session", s.managerSessionHandler(api.handleSession))
	mux.HandleFunc("/api/v1/session/rotate", s.authMiddleware(s.handleSessionRotate))
	mux.HandleFunc("/api/v1/session/logout", s.authMiddleware(s.handleSessionLogout))
	mux.HandleFunc("/api/v1/manager/assignments", s.authMiddleware(h.handleManagerAssignments))
	mux.HandleFunc("/api/v1/manager/metrics", s.authMiddleware(h.handleManagerMetrics))
	mux.HandleFunc("/api/v1/manager/usage", s.authMiddleware(h.handleManagerUsage))
	mux.HandleFunc("/api/v1/manager/history", s.authMiddleware(h.handleManagerHistory))
	mux.HandleFunc("/api/v1/manager/subscriptions", s.authMiddleware(h.handleManagerSubscriptions))
	mux.HandleFunc("/api/v1/manager/subscriptions/link", s.authMiddleware(h.handleManagerSubscriptions))
	mux.HandleFunc("/api/v1/manager/subscriptions/history", s.authMiddleware(h.handleManagerSubscriptions))
	mux.HandleFunc("/api/v1/manager/report", s.authMiddleware(h.handleManagerReport))
	mux.HandleFunc("/api/v1/manager/access", s.authMiddleware(s.handleManagerAccess))
	mux.HandleFunc("/api/v1/resources", s.authMiddleware(h.handleManagerResourcesList))
}

func (s *Server) handleManagerAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	mode := "authenticated"
	if s.managerInternal {
		mode = "internal-network"
	}
	writeJSON(w, http.StatusOK, map[string]string{"access_mode": mode})
}
