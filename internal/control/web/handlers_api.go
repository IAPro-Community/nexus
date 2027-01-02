package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/workspace"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	coreprovider "github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/profile"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

type APIHandler struct {
	auth          *AuthManager
	reg           *registry.Registry
	runtimes      *nexus.RuntimeApplicationService
	drivers       *driver.Registry
	quotaEng      *quota.Engine
	resumeSession func(http.ResponseWriter, *http.Request) (*Session, bool)
}

func (h *APIHandler) findProvider(id string) (driver.ControlDriver, bool) {
	for _, candidate := range h.drivers.List() {
		if strings.EqualFold(candidate.ProviderID(), id) {
			return candidate, true
		}
	}
	return nil, false
}

func NewAPIHandler(auth *AuthManager) *APIHandler {
	reg := registry.DefaultRegistry()
	drivers := driver.DefaultRegistry()
	launch := launcher.Default()
	return &APIHandler{
		auth:     auth,
		reg:      reg,
		runtimes: nexus.NewRuntimeApplicationService(reg, launch, drivers),
		drivers:  drivers,
		quotaEng: quota.NewEngine(5 * time.Minute),
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, APIError{
		Error: security.Redact(msg),
		Code:  stableErrorCode(status, msg),
	})
}

func stableErrorCode(status int, message string) string {
	lower := strings.ToLower(message)
	known := []struct {
		fragment string
		code     string
	}{
		{nexus.ErrDatabaseUnavailable.Error(), "DATABASE_UNAVAILABLE"},
		{"intervention_already_resolved", "INTERVENTION_ALREADY_RESOLVED"},
		{"stale_intervention", "STALE_INTERVENTION"},
		{"unknown_external_outcome", "UNKNOWN_EXTERNAL_OUTCOME"},
		{"dispatch outcome is unknown", "UNKNOWN_EXTERNAL_OUTCOME"},
		{"invalid_intervention_option", "INVALID_INTERVENTION_OPTION"},
		{"intervention_policy_denied", "INTERVENTION_POLICY_DENIED"},
		{"continuity recovery", "CONTINUITY_RECOVERY_REQUIRED"},
		{"quota", "QUOTA_UNKNOWN"},
		{"rate limit", "RATE_LIMITED"},
		{"not registered for this project", "WORKTREE_NOT_REGISTERED"},
		{"nexus intelligence unavailable", "INTELLIGENCE_UNAVAILABLE"},
	}
	for _, candidate := range known {
		if strings.Contains(lower, candidate.fragment) {
			return candidate.code
		}
	}
	if strings.Contains(lower, "not found") {
		for _, candidate := range []struct {
			fragment string
			code     string
		}{
			{"project", "PROJECT_NOT_FOUND"},
			{"session", "SESSION_NOT_FOUND"},
			{"runtime", "RUNTIME_NOT_RUNNING"},
			{"mission", "MISSION_NOT_FOUND"},
		} {
			if strings.Contains(lower, candidate.fragment) {
				return candidate.code
			}
		}
		return "NOT_FOUND"
	}
	if strings.Contains(lower, "provider") && strings.Contains(lower, "unavailable") {
		return "PROVIDER_UNAVAILABLE"
	}
	if strings.Contains(lower, "workspace") && strings.Contains(lower, "invalid") {
		return "WORKSPACE_INVALID"
	}
	switch status {
	case http.StatusBadRequest:
		return "INVALID_REQUEST"
	case http.StatusUnauthorized:
		return "AUTH_REQUIRED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusTooManyRequests:
		return "RATE_LIMITED"
	case http.StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	case http.StatusInternalServerError:
		return "INTERNAL_ERROR"
	default:
		return "HTTP_ERROR"
	}
}

func sanitizeSession(s registry.RuntimeSession) registry.RuntimeSession {
	// Expose process generations as exact decimal text. Go int64 generation
	// tokens can exceed JS's safe integer range, so client-side numeric
	// equality is not a valid attention response precondition.
	s.AttentionGeneration = fmt.Sprintf("%d:%d", s.HostGeneration, s.ProviderGeneration)
	s.Env = nil
	s.Args = nil
	s.Binary = ""
	s.AttentionSubmission = nil
	needsYou := s.NeedsYou()
	s.NeedsYouNow = &needsYou
	if agent, ok := s.Foreground(); ok {
		s.ForegroundAgent = &agent
	}
	return s
}

// Health Handler
func (h *APIHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"version":   buildinfo.Version,
	})
}

// handleSystemInfo exposes the stable API metadata needed by clients to
// negotiate capabilities without duplicating provider knowledge. It is
// intentionally read-only and derives capabilities from the existing driver
// registry rather than adding another provider switch.
func (h *APIHandler) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	h.handleSystemInfoWith(w, r, false)
}

// handleSystemInfoWith allows the caller to report whether the SDK Remote
// Connect host was composed at startup. The legacy response is unchanged.
func (h *APIHandler) handleSystemInfoWith(w http.ResponseWriter, r *http.Request, remoteConnectSDK bool) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	providerIDs := make([]string, 0)
	capabilities := make(map[string]driver.ControlCapabilities)
	for _, registered := range h.drivers.List() {
		providerID := registered.ProviderID()
		providerIDs = append(providerIDs, providerID)
		capabilities[providerID] = registered.Capabilities(r.Context(), model.Profile{Provider: providerID})
	}
	sort.Strings(providerIDs)

	writeJSON(w, http.StatusOK, newSystemInfoResponse(capabilities, providerIDs, remoteConnectSDK))
}

// Session Handler (checks authentication status & returns CSRF token)
func (h *APIHandler) handleSession(w http.ResponseWriter, r *http.Request) {
	sess := h.auth.AuthenticateRequest(r)
	resumed := false
	if sess == nil && h.resumeSession != nil {
		if resumedSess, ok := h.resumeSession(w, r); ok && resumedSess != nil {
			sess = resumedSess
			resumed = true
		}
	}
	if sess == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"authenticated": false,
		})
		return
	}
	requestCookie, cookieErr := r.Cookie(sessionCookieName)
	if !strings.HasPrefix(sess.ID, "manager-lan:") && (cookieErr != nil || requestCookie.Value != sess.ID) {
		remaining := int(time.Until(sess.ExpiresAt).Seconds())
		if remaining < 1 {
			remaining = 1
		}
		http.SetCookie(w, frameCookie(&http.Cookie{
			Name:     sessionCookieName,
			Value:    sess.ID,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
			Secure:   h.auth != nil && (h.auth.IsTunnelActive() || !isLoopbackHost(h.auth.listenHost)),
			Expires:  sess.ExpiresAt,
			MaxAge:   remaining,
		}, sess))
	}
	payload := map[string]any{
		"authenticated": true,
		"csrf_token":    sess.CSRFToken,
		"expires_at":    sess.ExpiresAt,
		"idle_timeout":  int(sessionIdleTTL.Seconds()),
		"role":          sessionRole(sess),
	}
	if resumed {
		payload["resumed"] = true
	}
	writeJSON(w, http.StatusOK, payload)
}

// Workspaces / Projects Handler
func (h *APIHandler) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	wsStore := workspace.DefaultStore()

	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, wsStore.List())
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			Path string `json:"path"`
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		proj, err := wsStore.Add(req.Path, req.Name)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, proj)
		return
	}

	if r.Method == http.MethodDelete {
		idOrPath := r.URL.Query().Get("path")
		if idOrPath == "" {
			idOrPath = r.URL.Query().Get("id")
		}
		if idOrPath == "" {
			writeError(w, http.StatusBadRequest, "missing path or id query param")
			return
		}
		if err := wsStore.Remove(idOrPath); err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// Runtimes List & Start Handler
func (h *APIHandler) handleRuntimes(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Dashboards get project and user-facing runtimes only; ?scope=all also
		// returns provider-scoped terminal plumbing.
		list := h.runtimes.ListVisible
		if r.URL.Query().Get("scope") == "all" {
			list = h.runtimes.List
		}
		all, err := list(r.Context())
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		sanitized := make([]registry.RuntimeSession, len(all))
		for i, s := range all {
			clean := sanitizeSession(s)
			if agentID, err := nexus.Default().ResolveAgentByRuntimeID(s.RuntimeID); err == nil {
				clean.AgentID = agentID
			}
			sanitized[i] = clean
		}
		writeJSON(w, http.StatusOK, sanitized)
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			Title         string   `json:"title"`
			ProviderID    string   `json:"provider"`
			ProfileID     string   `json:"profile"`
			Workspace     string   `json:"workspace"`
			Args          []string `json:"args"`
			AgentProtocol string   `json:"agent_protocol,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if req.Workspace == "" {
			req.Workspace, _ = os.Getwd()
		}
		workspace.DefaultStore().Touch(req.Workspace)

		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		options := map[string]any{}
		if req.AgentProtocol != "" {
			options["agent_protocol"] = req.AgentProtocol
		}
		sess, err := h.runtimes.Start(ctx, launcher.LaunchOptions{
			Title:      req.Title,
			ProviderID: req.ProviderID,
			ProfileID:  req.ProfileID,
			Workspace:  req.Workspace,
			Args:       req.Args,
			Options:    options,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		cleanSess := sanitizeSession(*sess)
		writeJSON(w, http.StatusCreated, cleanSess)
		return
	}

	if r.Method == http.MethodDelete {
		cleaned, purged, err := h.runtimes.Cleanup(r.Context())
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"cleaned": cleaned,
			"purged":  purged,
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// Runtime Detail, Stop, Handoff, Continue Handlers
func (h *APIHandler) handleRuntimeDetail(w http.ResponseWriter, r *http.Request) {
	// Path: /api/v1/runtimes/<id>[/<action>]
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/runtimes/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusBadRequest, "missing runtime ID")
		return
	}

	runtimeID := parts[0]
	sess, err := h.runtimes.Get(r.Context(), runtimeID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// GET detail
	if len(parts) == 1 && r.Method == http.MethodGet {
		_, caps, detailErr := h.runtimes.Detail(r.Context(), runtimeID)
		if detailErr != nil {
			writeError(w, http.StatusNotFound, detailErr.Error())
			return
		}
		var effCaps *driver.EffectiveCapabilities
		if caps != nil {
			effCaps = caps
		}
		cleanSess := sanitizeSession(sess)
		writeJSON(w, http.StatusOK, RuntimeDetailResponse{
			Session:      cleanSess,
			Capabilities: effCaps,
		})
		return
	}

	// The same diagnosis `nexus doctor terminal` prints, for the screen.
	if len(parts) == 2 && parts[1] == "health" && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, registry.DiagnoseRuntimeHealth(sess, time.Now().UTC()))
		return
	}

	// DELETE runtime record
	if len(parts) == 1 && r.Method == http.MethodDelete {
		// The registry refuses to drop a row whose continuity recovery is still
		// unresolved. Reporting success there would tell the caller the runtime
		// is gone while the journal, the claim and the row remain.
		if err := h.runtimes.Delete(r.Context(), runtimeID); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, registry.ErrContinuityRecoveryRequired) {
				status = http.StatusConflict
			}
			writeError(w, status, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		return
	}

	// Actions: stop, handoff, continue
	if len(parts) == 2 && r.Method == http.MethodPost {
		action := parts[1]
		switch action {
		case "stop":
			_ = h.runtimes.Stop(r.Context(), runtimeID)
			// Wait briefly for the host to reap the child (shells SIGKILL after 250ms).
			if err := h.runtimes.WaitForExit(r.Context(), runtimeID, 1500*time.Millisecond); err != nil {
				writeError(w, http.StatusRequestTimeout, err.Error())
				return
			}
			_ = h.runtimes.MarkStopped(r.Context(), runtimeID)
			writeJSON(w, http.StatusOK, map[string]any{
				"ok": true, "code": "STOP_REQUESTED", "runtime_id": runtimeID,
				"action": "stop", "state": string(registry.StateStopped),
				"message": "runtime stopped", "correlation_id": sess.LineageID,
				"status": "stopped",
			})
			return

		case "handoff":
			var payload struct {
				Target string `json:"target"` // provider:profile
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Target == "" {
				writeError(w, http.StatusBadRequest, "missing target profile")
				return
			}
			newSess, err := h.runtimes.AccountHandoff(r.Context(), runtimeID, payload.Target)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			cleanSess := sanitizeSession(*newSess)
			writeJSON(w, http.StatusOK, cleanSess)
			return

		case "continue":
			var payload struct {
				TargetProvider string `json:"provider"`
				TargetProfile  string `json:"profile"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.TargetProvider == "" {
				writeError(w, http.StatusBadRequest, "missing target provider")
				return
			}
			newSess, err := h.runtimes.ContextHandoff(r.Context(), runtimeID, payload.TargetProvider, payload.TargetProfile)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			cleanSess := sanitizeSession(*newSess)
			writeJSON(w, http.StatusOK, cleanSess)
			return

		case "title":
			var payload struct {
				Title string `json:"title"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				writeError(w, http.StatusBadRequest, "invalid payload")
				return
			}
			if err := h.runtimes.UpdateTitle(r.Context(), runtimeID, payload.Title); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "title": payload.Title})
			return

		case "respond-attention":
			var payload struct {
				Input    string `json:"input"`
				OptionID string `json:"option_id"`
				registry.AttentionResponseExpectation
			}
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&payload); err != nil {
				writeError(w, http.StatusBadRequest, "invalid attention response payload")
				return
			}
			if (payload.Input == "") == (payload.OptionID == "") {
				writeError(w, http.StatusBadRequest, "provide exactly one response input or option")
				return
			}
			var err error
			if payload.OptionID != "" {
				err = h.runtimes.ChooseAttention(r.Context(), runtimeID, payload.AttentionResponseExpectation, payload.OptionID)
			} else {
				err = h.runtimes.RespondToAttention(r.Context(), runtimeID, payload.AttentionResponseExpectation, payload.Input)
			}
			switch {
			case errors.Is(err, nexus.ErrAttentionHostIncompatible):
				writeError(w, http.StatusConflict, "runtime host does not support quick responses; open the terminal to answer")
			case errors.Is(err, nexus.ErrAttentionDraft):
				writeJSON(w, http.StatusConflict, map[string]string{
					"error": "there is unsent text in the terminal; send or erase it first",
					"code":  "ATTENTION_INPUT_DRAFT",
				})
			case errors.Is(err, registry.ErrAttentionConflict):
				writeError(w, http.StatusConflict, "attention changed or already submitted; open the terminal")
			case errors.Is(err, nexus.ErrAttentionInput):
				writeError(w, http.StatusBadRequest, "invalid single-turn response")
			case err != nil:
				writeError(w, http.StatusBadGateway, "attention delivery uncertain; open the terminal")
			default:
				writeJSON(w, http.StatusAccepted, map[string]string{
					"status": "submitted", "runtime_id": runtimeID,
				})
			}
			return
		}
	}

	writeError(w, http.StatusBadRequest, "unknown runtime endpoint")
}

// Providers Handler
func (h *APIHandler) handleProviders(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req struct {
			Provider string `json:"provider"`
			Profile  string `json:"profile"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Provider) == "" {
			writeError(w, http.StatusBadRequest, "provider is required")
			return
		}
		req.Provider = strings.ToLower(strings.TrimSpace(req.Provider))
		if req.Profile == "" {
			req.Profile = req.Provider
		}
		if _, ok := h.findProvider(req.Provider); !ok {
			writeError(w, http.StatusNotFound, "provider not found")
			return
		}
		if profile.Exists(req.Provider, req.Profile) {
			writeError(w, http.StatusConflict, "profile already exists")
			return
		}
		created, err := profile.Create(req.Provider, req.Profile)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		// A profile may inherit the host CLI login at creation time. Report the
		// real state instead of assuming authentication is pending, so the first
		// run can explain where the credential came from.
		state := coreprovider.PendingAuth
		var authSource *model.AuthSource
		if src, ok := profile.AuthSource(req.Provider, req.Profile); ok {
			authSource = &src
			if info := profile.GetAccountInfo(req.Provider, req.Profile); info.Authenticated {
				state = coreprovider.RegisteredAuthenticated
			}
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"profile":     created,
			"state":       state,
			"auth_source": authSource,
		})
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	type ProviderView struct {
		ID                string                       `json:"id"`
		DisplayName       string                       `json:"display_name,omitempty"`
		ShortBadge        string                       `json:"short_badge,omitempty"`
		InstallGuideURL   string                       `json:"install_guide_url,omitempty"`
		Installer         *officialInstall             `json:"installer,omitempty"`
		AuthKind          string                       `json:"auth_kind,omitempty"`
		Installed         bool                         `json:"installed"`
		Version           string                       `json:"version"`
		ControlLevel      registry.ControlLevel        `json:"control_level"`
		StructuredModes   []string                     `json:"structured_modes,omitempty"`
		Capabilities      driver.EffectiveCapabilities `json:"capabilities"`
		RegistrationState string                       `json:"registration_state,omitempty"`
		BinaryPath        string                       `json:"binary_path,omitempty"`
		HostSession       *model.HostAuthDetection     `json:"host_session,omitempty"`
	}
	if os.Getenv("NEXUS_DOCS_CAPTURE") == "1" {
		// Documentation captures must never disclose which provider binaries or
		// versions happen to be installed on the capture host.
		demo := driver.NewShellDriver().EffectiveCaps(r.Context(), model.Profile{
			Name: "docs-fixture",
		})
		writeJSON(w, http.StatusOK, []ProviderView{{
			ID:           "demo-provider",
			Installed:    true,
			Version:      "synthetic-fixture",
			ControlLevel: demo.ControlLevel,
			Capabilities: demo,
		}})
		return
	}

	// A CLI installed a moment ago may have created its folder after Nexus
	// started; look again before saying it is missing.
	nexusruntime.EnsureCLIPath()

	drivers := h.drivers.List()

	showInternal := r.URL.Query().Get("internal") == "true"
	var selectedDrivers []driver.ControlDriver
	for _, d := range drivers {
		if !showInternal && (d.ProviderID() == "fake" || d.ProviderID() == "shell") {
			continue
		}
		selectedDrivers = append(selectedDrivers, d)
	}

	res := make([]ProviderView, len(selectedDrivers))
	// List profiles once to avoid N concurrent filesystem scans per provider.
	// Failure leaves registration UNKNOWN instead of inventing unregistered.
	registeredProfiles, profilesErr := profile.List()
	var wg sync.WaitGroup
	for i, d := range selectedDrivers {
		wg.Add(1)
		go func(idx int, drv driver.ControlDriver) {
			defer wg.Done()
			// JavaScript-based provider CLIs (Cursor's status probe alone can
			// take ~8s cold) can exceed two seconds while the first-run screen
			// and system doctor load concurrently. Probes already run
			// concurrently per driver, so the budget bounds the slowest probe
			// without serializing the page.
			pctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
			defer cancel()
			det, _ := drv.Detect(pctx)
			caps := drv.EffectiveCaps(pctx, model.Profile{Name: "default", Provider: drv.ProviderID()})
			res[idx] = ProviderView{
				ID:           drv.ProviderID(),
				Installed:    det.Installed,
				Version:      det.Version,
				ControlLevel: caps.ControlLevel,
				Capabilities: caps,
				BinaryPath:   det.BinaryPath,
			}
			if provSpec, ok := spec.Get(drv.ProviderID()); ok {
				res[idx].DisplayName = provSpec.DisplayName
				res[idx].ShortBadge = provSpec.ShortBadge
				res[idx].InstallGuideURL = provSpec.InstallGuideURL
				res[idx].AuthKind = string(provSpec.AuthKind)
			}
			if !det.Installed {
				res[idx].Installer = installerFor(drv.ProviderID())
			}
			// Discovery is an explicit experimental declaration, not a claim
			// that the installed CLI version passed authenticated E2E.
			if det.Installed && os.Getenv("NEXUS_EXPERIMENTAL_HARNESSES") == "1" {
				res[idx].StructuredModes = driver.WireProtocolsForProvider(drv.ProviderID())
			}
			if det.Installed {
				if hostAuth, ok := profile.DetectHostAuth(pctx, drv.ProviderID()); ok && hostAuth.Available {
					res[idx].HostSession = &hostAuth
				}
			}
			if profilesErr != nil {
				if det.Installed {
					res[idx].RegistrationState = string(coreprovider.RegistrationUnknown)
				}
				return
			}
			res[idx].RegistrationState = providerRegistrationState(
				pctx, drv.ProviderID(), det.Installed, registeredProfiles,
				func(ctx context.Context, p model.Profile) (bool, error) {
					info, err := profile.GetAccountInfoContext(ctx, p.Provider, p.Name)
					return info.Authenticated, err
				},
			)
		}(i, d)
	}
	wg.Wait()
	writeJSON(w, http.StatusOK, res)
}

// providerRegistrationState reports only confirmed account readiness. A pending
// profile cannot overwrite a previously detected authenticated profile.
// Disabled profiles and CLIs missing on the machine do not count as ready.
func providerRegistrationState(
	ctx context.Context, providerID string, installed bool, profiles []model.Profile,
	authenticated func(context.Context, model.Profile) (bool, error),
) string {
	if !installed {
		return ""
	}
	state := string(coreprovider.InstalledUnregistered)
	unverified := false
	for _, registered := range profiles {
		if registered.Provider != providerID || registered.Disabled {
			continue
		}
		if err := ctx.Err(); err != nil {
			return string(coreprovider.RegistrationUnknown)
		}
		isAuthenticated, err := authenticated(ctx, registered)
		if err != nil {
			unverified = true
			continue
		}
		if isAuthenticated {
			return string(coreprovider.RegisteredAuthenticated)
		}
		state = string(coreprovider.PendingAuth)
	}
	if unverified || ctx.Err() != nil {
		return string(coreprovider.RegistrationUnknown)
	}
	return state
}

// Profiles Handler
func (h *APIHandler) handleProfiles(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		profiles, _ := profile.List()
		writeJSON(w, http.StatusOK, profiles)
		return
	}
	if r.Method == http.MethodDelete {
		var body struct {
			Provider string `json:"provider"`
			Profile  string `json:"profile"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		prov := strings.TrimSpace(body.Provider)
		if prov == "" {
			prov = strings.TrimSpace(r.URL.Query().Get("provider"))
		}
		name := strings.TrimSpace(body.Profile)
		if name == "" {
			name = strings.TrimSpace(r.URL.Query().Get("profile"))
		}
		if name == "" {
			name = strings.TrimSpace(r.URL.Query().Get("name"))
		}
		if prov == "" || name == "" {
			writeError(w, http.StatusBadRequest, "provider and profile are required")
			return
		}
		if err := profile.Delete(prov, name); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "deleted": true})
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (h *APIHandler) handleHostSessionImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	results, err := profile.ImportHostSessions(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not inspect local provider profiles")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func (h *APIHandler) handleProfileDefault(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Provider string `json:"provider"`
		Profile  string `json:"profile"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Provider) == "" || strings.TrimSpace(req.Profile) == "" {
		writeError(w, http.StatusBadRequest, "provider and profile are required")
		return
	}
	if err := config.SetDefaultProfile(strings.TrimSpace(req.Provider), strings.TrimSpace(req.Profile)); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "provider": req.Provider, "profile": req.Profile})
}

func (h *APIHandler) handleProfileLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Provider string `json:"provider"`
		Profile  string `json:"profile"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Provider) == "" || strings.TrimSpace(req.Profile) == "" {
		writeError(w, http.StatusBadRequest, "provider and profile are required")
		return
	}
	prov := strings.TrimSpace(req.Provider)
	name := strings.TrimSpace(req.Profile)
	if _, err := config.ProfileRoot(prov, name); err != nil {
		writeError(w, http.StatusBadRequest, "invalid provider or profile")
		return
	}

	p := model.Profile{Provider: prov, Name: name}
	// The provider adapter registry (not the control driver registry) owns
	// AuthProvider implementations: ControlDriver never implements Logout, so
	// the previous type-assertion silently skipped provider-side logout and
	// left active credentials for every provider except Codex.
	if adapter, ok := profile.Registry().Get(prov); ok {
		if authProv, ok := adapter.(coreprovider.AuthProvider); ok {
			if err := authProv.Logout(r.Context(), p); err != nil {
				// A provider-side logout failure must be visible: the caller
				// believes credentials were revoked.
				writeJSON(w, http.StatusOK, map[string]any{
					"status":     "partial",
					"logged_out": false,
					"provider":   prov,
					"profile":    name,
					"error":      "provider logout failed: " + err.Error(),
				})
				return
			}
		}
	}
	if home, err := config.ProfileHome(prov, name); err == nil {
		_ = os.Remove(filepath.Join(home, "auth.json"))
		_ = os.Remove(filepath.Join(home, "."+prov, "auth.json"))
	}
	_ = profile.ClearAuthSource(prov, name)
	// Do not let the next quota read silently re-adopt the host login that the
	// user just disconnected from this profile.
	_ = profile.SuppressHostAuthLink(prov, name)
	_ = profile.RefreshUsageSnapshot(prov, name)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "logged_out": true})
}

// Events Handler
func (h *APIHandler) handleEvents(w http.ResponseWriter, r *http.Request) {
	runtimeID := r.URL.Query().Get("runtime_id")
	limit := 50
	evs := events.DefaultBus().GetHistory(runtimeID, limit)
	if evs == nil {
		evs = []events.Event{}
	}
	if accountID := strings.TrimSpace(r.URL.Query().Get("account_id")); accountID != "" {
		providerID := strings.TrimSpace(r.URL.Query().Get("provider_id"))
		identityVersion := strings.TrimSpace(r.URL.Query().Get("identity_version"))
		filtered := evs[:0]
		for _, ev := range evs {
			scope := ev.AccountScope
			if scope.AccountID != accountID || (providerID != "" && scope.ProviderID != providerID) || (identityVersion != "" && scope.IdentityVersion != identityVersion) {
				continue
			}
			filtered = append(filtered, ev)
		}
		evs = filtered
	}
	for i := range evs {
		evs[i].Summary = security.Redact(evs[i].Summary)
	}
	writeJSON(w, http.StatusOK, evs)
}
