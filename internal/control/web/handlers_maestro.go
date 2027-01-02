package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/update"
)

// handleMaestroStatus GET /api/v1/maestro — returns Maestro integration status.
func (h *NexusHandler) handleMaestroStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	client := nexus.NewMaestroClient()
	status := client.Status()
	writeJSON(w, http.StatusOK, status)
}

func (h *NexusHandler) handleMaestroCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	client := nexus.NewMaestroClient()
	writeJSON(w, http.StatusOK, client.Catalog())
}

func (h *NexusHandler) handleMaestroSyncPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	preview, err := nexus.NewMaestroClient().SyncPreview()
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (h *NexusHandler) handleMaestroSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var preview nexus.SkillSyncPreview
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&preview); err != nil {
		writeError(w, http.StatusBadRequest, "invalid sync preview")
		return
	}
	result, err := nexus.NewMaestroClient().ApplySyncPreview(r.Context(), preview)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleMaestroAdvice POST /api/v1/maestro/advice — request Maestro recommendations.
func (h *NexusHandler) handleMaestroAdvice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		ProjectID string `json:"project_id"`
		AgentID   string `json:"agent_id"`
		Intent    string `json:"intent"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	client := nexus.NewMaestroClient()
	ctx := nexus.AdviceContext{
		ProjectID: body.ProjectID,
		AgentID:   body.AgentID,
	}
	resp, err := client.GetAdvice(ctx, body.Intent)
	if err != nil {
		// Return degraded response, not 500.
		writeJSON(w, http.StatusOK, map[string]any{
			"mode":     "OFF",
			"error":    err.Error(),
			"degraded": true,
		})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleMaestroVerify POST /api/v1/maestro/verify — evaluates completed checks and evidence references.
// Nexus remains the only executor; this endpoint sends policy inputs to Maestro and never runs checks.
func (h *NexusHandler) handleMaestroVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request nexus.MaestroVerifyRequest
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid Maestro verification request")
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid Maestro verification request")
		return
	}
	response, err := nexus.NewMaestroClient().Verify(r.Context(), request)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"verification": response,
			"error":        err.Error(),
			"degraded":     true,
		})
		return
	}
	writeJSON(w, http.StatusOK, response)
}

const systemUpdatesCacheTTL = 5 * time.Minute

// handleSystemUpdates GET /api/v1/system/updates — returns signed Nexus Update
// Service status plus explicit Maestro maintenance status. The POST endpoint
// below remains Maestro-only and never replaces the Nexus binary.
func (h *NexusHandler) handleSystemUpdates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	forceRefresh := r.URL.Query().Get("refresh") == "1"
	if !forceRefresh {
		h.systemUpdatesMu.Lock()
		if h.systemUpdatesCache != nil && time.Since(h.systemUpdatesCachedAt) < systemUpdatesCacheTTL {
			cached := maps.Clone(h.systemUpdatesCache)
			h.systemUpdatesMu.Unlock()
			writeJSON(w, http.StatusOK, cached)
			return
		}
		h.systemUpdatesMu.Unlock()
	}

	client := nexus.NewMaestroClient()
	mStatus := client.Status()
	// The capability Version is the integration contract ("bridge-v1"), not
	// the installed release; only a real semver takes part in the comparison.
	maestroVer := "unknown"
	maestroVersionStatus := "missing"
	if mStatus.Available {
		if installed := client.InstalledVersion(); installed != "" {
			maestroVer = installed
			maestroVersionStatus = "detected"
		}
	} else if outdated := client.OutdatedVersion(); outdated != "" {
		maestroVer = outdated
		maestroVersionStatus = "incompatible"
	}

	// The offered release is the newest one this Nexus supports, which is not
	// always the newest one published.
	maestroCtx, cancelMaestro := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancelMaestro()
	latestMaestroVer := publishedMaestroVersion(maestroCtx)
	updateAvailable := maestroUpdateAvailable(maestroVer, maestroVersionStatus, latestMaestroVer)

	nexusUpdateCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	nexusCheck, nexusErr := checkNexusUpdate(nexusUpdateCtx)
	if nexusCheck != nil && nexusCheck.Channel == "beta" && !nexusCheck.UpdateAvailable {
		// A beta should discover the signed stable channel once v1.0.0 ships.
		// Do not replace a newer beta with an older stable release.
		stableCheck, stableErr := checkNexusStableUpdate(nexusUpdateCtx)
		if stableErr == nil && stableCheck != nil && stableCheck.UpdateAvailable {
			nexusCheck, nexusErr = stableCheck, nil
		}
	}
	nexusLatestVersion := ""
	var nexusLatestSHA string
	nexusUpdateAvailable := false
	nexusInstallationMethod := update.MethodUnknown
	nexusAllowsSelfUpdate := false
	nexusChannel := "stable"
	nexusUpdateStatus := "up_to_date"
	var nexusUpdateInstruction string
	var nexusUpdateError string
	var nexusInstallerURL string
	var nexusReleaseURL string
	if nexusCheck != nil {
		nexusInstallationMethod = nexusCheck.InstallationMethod
		nexusAllowsSelfUpdate = nexusCheck.AllowsSelfUpdate
		nexusUpdateInstruction = nexusCheck.Instruction
		if nexusCheck.Channel != "" {
			nexusChannel = nexusCheck.Channel
		}
		if nexusErr == nil {
			nexusLatestVersion = nexusCheck.LatestVersion
			nexusLatestSHA = nexusCheck.LatestSHA
			nexusUpdateAvailable = nexusCheck.UpdateAvailable
			if nexusCheck.Channel == "stable" && strings.Contains(buildinfo.Version, "-beta.") &&
				nexusCheck.InstallationMethod == update.MethodStandalone {
				nexusUpdateInstruction = "nexus update --channel=stable"
			}
			if nexusUpdateAvailable {
				nexusUpdateStatus = "update_available"
				// Only advertise links after the signed manifest validates. Downloads
				// outside the public canonical repository are not presented as an
				// "official installer", even when a custom registry was configured.
				nexusReleaseURL = "https://github.com/IAPro-Community/nexus/releases/tag/" +
					update.ChannelPointerTag(nexusChannel)
				if nexusCheck.InstallerArtifact != nil &&
					isOfficialNexusInstallerURL(nexusCheck.InstallerArtifact.URL) {
					nexusInstallerURL = nexusCheck.InstallerArtifact.URL
				}
			}
		}
	}
	if nexusErr != nil {
		nexusLatestVersion = ""
		if errors.Is(nexusErr, update.ErrManifestNotPublished) {
			nexusUpdateStatus = "channel_not_published"
			nexusReleaseURL = "https://github.com/IAPro-Community/nexus/releases"
		} else {
			nexusUpdateStatus = "unavailable"
			nexusUpdateError = nexusErr.Error()
		}
	}

	payload := map[string]any{
		"nexus_version":             buildinfo.Version,
		"nexus_commit":              buildinfo.Commit,
		"nexus_build_date":          buildinfo.BuildDate,
		"nexus_latest_version":      nexusLatestVersion,
		"nexus_latest_sha":          nexusLatestSHA,
		"nexus_update_available":    nexusUpdateAvailable,
		"nexus_update_status":       nexusUpdateStatus,
		"nexus_update_error":        nexusUpdateError,
		"nexus_update_instruction":  nexusUpdateInstruction,
		"nexus_installer_url":       nexusInstallerURL,
		"nexus_release_url":         nexusReleaseURL,
		"channel":                   nexusChannel,
		"installation_method":       nexusInstallationMethod,
		"allows_self_update":        nexusAllowsSelfUpdate,
		"nexus_installation_method": nexusInstallationMethod,
		"nexus_allows_self_update":  nexusAllowsSelfUpdate,
		"maestro_version":           maestroVer,
		"maestro_version_status":    maestroVersionStatus,
		"maestro_latest_version":    latestMaestroVer,
		"maestro_available":         mStatus.Available,
		"maestro_minimum_version":   nexus.MinMaestroVersion,
		"maestro_installable":       maestroInstallerAvailable(),
		"update_available":          updateAvailable,
	}

	h.systemUpdatesMu.Lock()
	h.systemUpdatesCache = maps.Clone(payload)
	h.systemUpdatesCachedAt = time.Now()
	h.systemUpdatesMu.Unlock()

	writeJSON(w, http.StatusOK, payload)
}

// isOfficialNexusInstallerURL prevents the native app's external-link action
// from representing a third-party URL as a verified official package.
func isOfficialNexusInstallerURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Hostname(), "github.com") ||
		u.Port() != "" || u.User != nil {
		return false
	}
	return strings.HasPrefix(u.EscapedPath(), "/IAPro-Community/nexus/releases/download/") &&
		!strings.HasSuffix(u.Path, "/")
}

// Explicit Maestro maintenance. Tests stub these to avoid npm.
var (
	performSystemUpdate       = nexus.PerformSystemUpdate
	publishedMaestroVersion   = nexus.PublishedMaestroVersion
	maestroInstallerAvailable = nexus.MaestroInstallerAvailable
)

// handleMaestroUpdate POST /api/v1/maestro/update — installs or updates Maestro
// only after an explicit product, target and confirmation contract. Both
// accepted targets mean the newest release this Nexus supports; "latest" is
// what clients released before 1.1.0 send.
func (h *NexusHandler) handleMaestroUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var request struct {
		Product       string `json:"product"`
		TargetVersion string `json:"target_version"`
		Confirmed     bool   `json:"confirmed"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil ||
		request.Product != "maestro" || !request.Confirmed ||
		(request.TargetVersion != "compatible" && request.TargetVersion != "latest") {
		writeError(w, http.StatusBadRequest, "explicit Maestro update requires product=maestro, target_version=compatible, and confirmed=true")
		return
	}
	// npm may take minutes, longer than the server waits to write a reply.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(maestroUpdateDeadline))
	result := performSystemUpdate()
	// The cached status describes the computer before this change.
	h.systemUpdatesMu.Lock()
	h.systemUpdatesCache = nil
	h.systemUpdatesMu.Unlock()
	writeJSON(w, http.StatusOK, result)
}

// maestroUpdateDeadline covers the registry lookup, the npm install and the
// detection that follows.
const maestroUpdateDeadline = 8 * time.Minute

// maestroUpdateAvailable reports an update only when the installed release is
// known and the registry publishes a strictly newer one. An unknown installed
// version is never treated as outdated: that comparison was never made.
func maestroUpdateAvailable(installed, installedStatus, latest string) bool {
	if installedStatus != "detected" || installed == "" || latest == "" {
		return false
	}
	return update.CompareVersions(installed, latest) < 0
}
