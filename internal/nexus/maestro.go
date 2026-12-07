package nexus

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

// MaestroVersion is the contract version for Maestro integration.
const MaestroVersion = "1.0.0"

// MaestroMode represents the Maestro integration mode.
type MaestroMode string

const (
	MaestroOff         MaestroMode = "OFF"
	MaestroAssist      MaestroMode = "ASSIST"
	MaestroOrchestrate MaestroMode = "ORCHESTRATE"
)

// MaestroLifecycle identifies the phase for which optional Maestro guidance
// is requested. Nexus owns execution and resource allocation; Maestro only
// advises the phase-specific process.
type MaestroLifecycle string

const (
	MaestroLifecyclePlan     MaestroLifecycle = "PLAN"
	MaestroLifecycleTask     MaestroLifecycle = "TASK"
	MaestroLifecycleRecovery MaestroLifecycle = "RECOVERY"
	MaestroLifecycleVerify   MaestroLifecycle = "VERIFY"
)

// MaestroSkillDesc describes a single canonical skill provided by Maestro.
type MaestroSkillDesc struct {
	ID          string   `json:"id"`
	Version     string   `json:"version,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category,omitempty"`
	Risk        string   `json:"risk,omitempty"`
	Triggers    []string `json:"triggers,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	Prompt      string   `json:"prompt,omitempty"`
}

// SkillSource identifies where a skill was discovered. It is deliberately
// part of the API contract: discovery is not the same thing as installation.
type SkillSource string

const (
	SkillSourceCanonical SkillSource = "canonical"
	SkillSourceCommunity SkillSource = "community"
	SkillSourceCodex     SkillSource = "codex"
)

type SkillAvailability string

const (
	SkillAvailable      SkillAvailability = "AVAILABLE"
	SkillSynchronizable SkillAvailability = "SYNCHRONIZABLE"
	SkillTaskOnly       SkillAvailability = "TASK_ONLY"
)

// CatalogSkill is the honest, UI-facing skill contract. Contract contains the
// complete SKILL.md content when it is safe to apply it to one task.
type CatalogSkill struct {
	MaestroSkillDesc
	Source       SkillSource       `json:"source"`
	Availability SkillAvailability `json:"availability"`
	Mode         string            `json:"activation_mode"`
	Root         string            `json:"root,omitempty"`
	Copies       int               `json:"copies"`
	Contract     string            `json:"contract,omitempty"`
}

type SkillCatalog struct {
	Operational []CatalogSkill `json:"operational"`
	Library     []CatalogSkill `json:"library"`
	Counts      struct {
		Operational int `json:"operational"`
		Library     int `json:"library"`
		Copies      int `json:"copies"`
	} `json:"counts"`
}

type SkillSyncPreview struct {
	ID      string   `json:"id"`
	DryRun  bool     `json:"dry_run"`
	Tool    string   `json:"tool"`
	Roots   []string `json:"roots"`
	Skills  []string `json:"skills"`
	Command string   `json:"command"`
	Output  string   `json:"output,omitempty"`
}

const maxSkillSyncOutput = 1 << 20

type boundedOutput struct {
	buf bytes.Buffer
	max int
}

// Write returns error when the accumulated output exceeds the configured
// limit; exec.Cmd.Run() failure is expected in this case and the caller
// should inspect the bounded buffer for whatever partial output succeeded.
func (b *boundedOutput) Write(p []byte) (int, error) {
	if len(p) > b.max-b.buf.Len() {
		return 0, fmt.Errorf("sync output exceeds %d bytes", b.max)
	}
	return b.buf.Write(p)
}

// catalogCache provides a short-lived in-memory cache for the skill catalog.
// SKILL.md files are expensive to read on every call; 30 s TTL is enough to
// avoid redundant I/O within a single interactive session while remaining
// fresh enough for edits made outside the process.
type catalogCache struct {
	mu        sync.RWMutex
	catalog   *SkillCatalog
	expiresAt time.Time
}

const catalogCacheTTL = 30 * time.Second

var globalCatalogCache catalogCache

func (c *MaestroClient) ApplySyncPreview(ctx context.Context, preview SkillSyncPreview) (*SkillSyncPreview, error) {
	current, err := c.SyncPreview()
	if err != nil {
		return nil, err
	}
	if preview.ID == "" || preview.ID != current.ID || filepath.Clean(preview.Tool) != filepath.Clean(current.Tool) {
		return nil, fmt.Errorf("sync preview is stale or not an official script")
	}
	base := strings.ToLower(filepath.Base(current.Tool))
	if base != "sync-skills.sh" && base != "sync-skills.ps1" {
		return nil, fmt.Errorf("sync tool is not executable on this platform")
	}
	// Allowlist: the tool must reside under a known .orquestrador root so that
	// an attacker who controls an arbitrary file on PATH cannot trick Nexus
	// into executing it with --apply.
	allowed := false
	toolAbs, _ := filepath.Abs(current.Tool)
	for _, dir := range findOrquestradorDirs() {
		if strings.HasPrefix(toolAbs, filepath.Clean(dir)+string(filepath.Separator)) {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, fmt.Errorf("sync tool path %q is outside known orquestrador roots", current.Tool)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd, err := syncScriptCommand(ctx, current.Tool, "--apply")
	if err != nil {
		return nil, err
	}
	var output boundedOutput
	output.max = maxSkillSyncOutput
	cmd.Stdout = &output
	cmd.Stderr = &output // capture stderr inside the bounded buffer
	err = cmd.Run()
	result := *current
	result.DryRun = false
	result.Output = output.buf.String()
	// Invalidate the catalog cache so the next Catalog() call picks up newly
	// synced skills.
	globalCatalogCache.mu.Lock()
	globalCatalogCache.catalog = nil
	globalCatalogCache.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("official skill sync failed: %w", err)
	}
	return &result, nil
}

func syncScriptInvocation(tool, action string, lookPath func(string) (string, error)) (string, []string, error) {
	tool = filepath.Clean(strings.TrimSpace(tool))
	action = strings.TrimSpace(action)
	if tool == "." || action == "" {
		return "", nil, fmt.Errorf("sync script and action are required")
	}
	if lookPath == nil {
		return "", nil, fmt.Errorf("sync script executable resolver is required")
	}

	base := strings.ToLower(filepath.Base(tool))
	switch {
	case strings.HasSuffix(base, ".sh"):
		bash, err := lookPath("bash")
		if err != nil {
			return "", nil, fmt.Errorf("bash is required to execute %s: %w", base, err)
		}
		return bash, []string{tool, action}, nil
	case strings.HasSuffix(base, ".ps1"):
		for _, candidate := range []string{"pwsh", "powershell.exe", "powershell"} {
			shell, err := lookPath(candidate)
			if err != nil {
				continue
			}
			args := []string{"-NoProfile", "-NonInteractive"}
			if strings.HasPrefix(strings.ToLower(filepath.Base(shell)), "powershell") {
				args = append(args, "-ExecutionPolicy", "Bypass")
			}
			args = append(args, "-File", tool, action)
			return shell, args, nil
		}
		return "", nil, fmt.Errorf("PowerShell is required to execute %s", base)
	default:
		return "", nil, fmt.Errorf("unsupported Maestro sync script %q", base)
	}
}

func syncScriptCommand(ctx context.Context, tool, action string) (*exec.Cmd, error) {
	binary, args, err := syncScriptInvocation(tool, action, exec.LookPath)
	if err != nil {
		return nil, err
	}
	return executil.CommandContext(ctx, binary, args...), nil
}

func (c *MaestroClient) SyncPreview() (*SkillSyncPreview, error) {
	dirs := findOrquestradorDirs()
	if len(dirs) == 0 {
		return nil, fmt.Errorf("maestro library root not found")
	}
	root := filepath.Clean(dirs[0])
	for _, candidate := range []string{filepath.Join(root, "sync-skills.sh"), filepath.Join(root, "sync-skills.ps1")} {
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		base := filepath.Base(candidate)
		if base != "sync-skills.sh" && base != "sync-skills.ps1" {
			continue
		}
		catalog := c.Catalog()
		skills := make([]string, 0, len(catalog.Library))
		for _, skill := range catalog.Library {
			if skill.Availability == SkillSynchronizable {
				skills = append(skills, skill.ID)
			}
		}
		preview := &SkillSyncPreview{ID: fmt.Sprintf("%x", sha256.Sum256([]byte(candidate+fmt.Sprintf("%d", info.ModTime().Unix())+strings.Join(skills, "\n")))), DryRun: true, Tool: candidate, Roots: dirs, Skills: skills, Command: base + " --dry-run"}
		var output boundedOutput
		output.max = maxSkillSyncOutput
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd, cmdErr := syncScriptCommand(ctx, candidate, "--dry-run")
		if cmdErr != nil {
			cancel()
			return nil, cmdErr
		}
		cmd.Stdout = &output
		cmd.Stderr = &output
		err = cmd.Run()
		cancel()
		if err != nil {
			return nil, fmt.Errorf("official skill sync dry-run failed: %w", err)
		}
		preview.Output = output.buf.String()
		return preview, nil
	}
	return nil, fmt.Errorf("official sync-skills script not found")
}

// MergeSkillCatalog deduplicates skills by stable ID while retaining the
// strongest usable source and the number of discovered copies.
func MergeSkillCatalog(groups ...[]CatalogSkill) SkillCatalog {
	merged := make(map[string]CatalogSkill)
	copies := make(map[string]int)
	priority := map[SkillAvailability]int{SkillAvailable: 3, SkillSynchronizable: 2, SkillTaskOnly: 1}
	for _, group := range groups {
		for _, skill := range group {
			id := strings.TrimSpace(skill.ID)
			if id == "" {
				continue
			}
			copies[id]++
			if old, ok := merged[id]; !ok || priority[skill.Availability] > priority[old.Availability] {
				merged[id] = skill
			}
		}
	}
	result := SkillCatalog{Operational: []CatalogSkill{}, Library: []CatalogSkill{}}
	for id, skill := range merged {
		skill.Copies = copies[id]
		result.Library = append(result.Library, skill)
		if skill.Availability == SkillAvailable {
			result.Operational = append(result.Operational, skill)
		}
	}
	sort.Slice(result.Library, func(i, j int) bool { return result.Library[i].ID < result.Library[j].ID })
	sort.Slice(result.Operational, func(i, j int) bool { return result.Operational[i].ID < result.Operational[j].ID })
	result.Counts.Operational = len(result.Operational)
	result.Counts.Library = len(result.Library)
	for _, skill := range result.Library {
		result.Counts.Copies += skill.Copies
	}
	return result
}

// MaestroCapability describes what the Maestro instance supports.
type MaestroCapability struct {
	// Version identifies the integration contract ("bridge-v1"), not the
	// installed Maestro release; see InstalledVersion.
	Version string `json:"version"`
	// InstalledVersion is the Maestro release reported by the Bridge
	// (serverInfo.version) or by `--version`; empty when neither is a semver.
	InstalledVersion string                     `json:"installed_version,omitempty"`
	Modes            []string                   `json:"modes"` // supported modes
	Contracts        MaestroContracts           `json:"contracts,omitempty"`
	Bridge           *MaestroBridgeCapabilities `json:"bridge,omitempty"`
	Skills           []MaestroSkillDesc         `json:"skills"`    // available skills
	Gates            []string                   `json:"gates"`     // available gate types
	Processes        []string                   `json:"processes"` // available process types
}

// MaestroBridgeCapabilities is the canonical, read-only capability projection
// negotiated from Orquestrador Maestro Bridge protocol v1.
type MaestroBridgeCapabilities struct {
	ProtocolVersion   int  `json:"protocol_version"`
	ProjectContext    bool `json:"project_context"`
	ContextBrief      bool `json:"context_brief"`
	PlansValidate     bool `json:"plans_validate"`
	ProjectCompose    bool `json:"project_compose"`
	PlansRoutePreview bool `json:"plans_route_preview"`
	RunsObserve       bool `json:"runs_observe"`
	SubmissionsRead   bool `json:"submissions_read"`
	SubmissionsPoll   bool `json:"submissions_poll"`
	SubmissionsCancel bool `json:"submissions_cancel"`
	RunsSubmit        bool `json:"runs_submit"`
	MemoryRead        bool `json:"memory_read"`
	MemoryWrite       bool `json:"memory_write"`
}

// MaestroContracts advertises independently versioned machine-readable CLI contracts.
type MaestroContracts struct {
	Advice       string `json:"advice,omitempty"`
	Verification string `json:"verification,omitempty"`
}

func (mc *MaestroCapability) SkillIDs() []string {
	if mc == nil {
		return nil
	}
	ids := make([]string, len(mc.Skills))
	for i, s := range mc.Skills {
		ids[i] = s.ID
	}
	return ids
}

// AdviceRequest is the structured request sent to Maestro for recommendations.
type AdviceRequest struct {
	Version   string           `json:"version"`
	Context   AdviceContext    `json:"context"`
	Intent    string           `json:"intent"`
	Scope     string           `json:"scope"` // "project" | "agent" | "task"
	Lifecycle MaestroLifecycle `json:"lifecycle"`
	Extra     map[string]any   `json:"extra,omitempty"`
}

// AdviceContext provides project/agent context for Maestro decisions.
type AdviceContext struct {
	ProjectID   string           `json:"project_id"`
	AgentID     string           `json:"agent_id,omitempty"`
	AgentStatus string           `json:"agent_status,omitempty"`
	Provider    string           `json:"provider,omitempty"`
	Profile     string           `json:"profile,omitempty"`
	Lifecycle   MaestroLifecycle `json:"lifecycle,omitempty"`
}

// AdviceResponse is the structured response from Maestro.
type AdviceResponse struct {
	Version     string           `json:"version"`
	Mode        MaestroMode      `json:"mode"`
	Lifecycle   MaestroLifecycle `json:"lifecycle"`
	Required    []Recommendation `json:"required"`
	Recommended []Recommendation `json:"recommended"`
	Optional    []Recommendation `json:"optional"`
	Explanation string           `json:"explanation,omitempty"`
	Degraded    bool             `json:"degraded,omitempty"`
}

type MaestroVerifyRequest struct {
	Version      string           `json:"version"`
	Lifecycle    MaestroLifecycle `json:"lifecycle"`
	ProjectID    string           `json:"project_id,omitempty"`
	MissionID    string           `json:"mission_id,omitempty"`
	ChangedPaths []string         `json:"changed_paths,omitempty"`
	Checks       []string         `json:"checks,omitempty"`        // completed checks; successful results use the PASS: prefix
	EvidenceRefs []string         `json:"evidence_refs,omitempty"` // opaque references; Maestro never opens them
	RiskSignals  []string         `json:"risk_signals,omitempty"`
}

type MaestroVerifyResponse struct {
	Version         string           `json:"version"`
	Lifecycle       MaestroLifecycle `json:"lifecycle"`
	Passed          bool             `json:"passed"` // policy verdict over caller-reported results and evidence refs
	RequiredActions []string         `json:"required_actions,omitempty"`
	Explanation     string           `json:"explanation,omitempty"`
	Degraded        bool             `json:"degraded,omitempty"`
}

// Recommendation is a single actionable recommendation from Maestro.
type Recommendation struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"` // "action" | "config" | "security" | "process"
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Apply       string         `json:"apply"` // action identifier
	Why         string         `json:"why"`   // explanation
	Risk        string         `json:"risk"`  // "low" | "medium" | "high"
	Gates       []string       `json:"gates,omitempty"`
	Skills      []string       `json:"skills,omitempty"`
	Verify      string         `json:"verify,omitempty"` // how to verify
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// MaestroStatus represents the current Maestro integration state.
type MaestroStatus struct {
	Available    bool               `json:"available"`
	Mode         MaestroMode        `json:"mode"`
	Capabilities *MaestroCapability `json:"capabilities,omitempty"`
	LastCheck    time.Time          `json:"last_check"`
	Error        string             `json:"error,omitempty"`
}

// MaestroClient handles communication with the Maestro process.
type MaestroClient struct {
	status     MaestroStatus
	maestroBin string // path to maestro binary
}

// NewMaestroClient creates a client that discovers the Maestro binary.
func NewMaestroClient() *MaestroClient {
	candidates := findMaestroBins()
	if len(candidates) == 0 {
		c := &MaestroClient{}
		c.checkAvailability()
		return c
	}

	var last *MaestroClient
	for _, bin := range candidates {
		candidate := &MaestroClient{maestroBin: bin}
		candidate.checkAvailability()
		if candidate.status.Available {
			return candidate
		}
		last = candidate
	}
	return last
}

func findMaestroBin() string {
	bins := findMaestroBins()
	if len(bins) == 0 {
		return ""
	}
	return bins[0]
}

func findMaestroBins() []string {
	if explicit := strings.TrimSpace(os.Getenv("NEXUS_MAESTRO_BIN")); explicit != "" {
		if strings.ContainsRune(explicit, filepath.Separator) {
			if info, err := os.Stat(explicit); err == nil && !info.IsDir() && info.Mode()&0111 != 0 {
				return []string{explicit}
			}
			return nil
		}
		if resolved, err := runtime.LookPath(explicit); err == nil && resolved != "" {
			return []string{resolved}
		}
		return nil
	}

	var candidates []string
	// Prefer the stable `maestro` alias before versioned Node package shims.
	// Multiple Node installations may expose stale `orquestrador-maestro`
	// commands earlier in PATH; every candidate must still pass the explicit
	// machine-readable contract before Nexus treats Maestro as available.
	for _, name := range []string{"maestro", "orquestrador-maestro", "orquestrador"} {
		if path, err := runtime.LookPath(name); err == nil && path != "" {
			candidates = appendUniqueMaestroPath(candidates, path)
		}
	}

	// Direct paths if not in PATH
	commonPaths := []string{
		"/usr/local/bin/orquestrador-maestro",
		"/usr/local/bin/maestro",
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		commonPaths = append(commonPaths, filepath.Join(home, ".local", "bin", "maestro"))
		commonPaths = append(commonPaths, filepath.Join(home, ".local", "bin", "orquestrador-maestro"))
		commonPaths = append(commonPaths, filepath.Join(home, ".orquestrador", "bin", "orquestrador-maestro"))
		commonPaths = append(commonPaths, filepath.Join(home, ".orquestrador", "bin", "maestro"))
		matches, _ := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin", "orquestrador-maestro"))
		commonPaths = append(commonPaths, matches...)
	}
	for _, p := range commonPaths {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0111 != 0 {
			candidates = appendUniqueMaestroPath(candidates, p)
		}
	}
	return candidates
}

func appendUniqueMaestroPath(paths []string, candidate string) []string {
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		resolved = candidate
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		resolved = filepath.Clean(candidate)
	}
	for _, existing := range paths {
		existingResolved, err := filepath.EvalSymlinks(existing)
		if err != nil {
			existingResolved = existing
		}
		existingResolved, err = filepath.Abs(existingResolved)
		if err != nil {
			existingResolved = filepath.Clean(existing)
		}
		if existingResolved == resolved {
			return paths
		}
	}
	return append(paths, candidate)
}

func findOrquestradorDirs() []string {
	var dirs []string
	// Explicit override is useful for CI and non-standard installations.
	if explicit := strings.TrimSpace(os.Getenv("NEXUS_ORQUESTRADOR_DIR")); explicit != "" {
		if fi, err := os.Stat(explicit); err == nil && fi.IsDir() {
			dirs = append(dirs, filepath.Clean(explicit))
			return dirs
		}
	}
	// Isolated ai-cli/Nexus profile homes are authoritative for the active
	// profile and must not be shadowed by the host user's global skill library.
	if dataDir, err := coreconfig.DataDir(); err == nil && dataDir != "" {
		pattern := filepath.Join(dataDir, "profiles", "*", "*", "home", ".orquestrador")
		matches, _ := filepath.Glob(pattern)
		sort.Strings(matches)
		for _, candidate := range matches {
			if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
				dirs = appendUniquePath(dirs, candidate)
			}
		}
	}
	// Host user home.
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidate := filepath.Join(home, ".orquestrador")
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			dirs = append(dirs, candidate)
		}
	}
	return dirs
}

func appendUniquePath(paths []string, candidate string) []string {
	candidate = filepath.Clean(candidate)
	for _, path := range paths {
		if filepath.Clean(path) == candidate {
			return paths
		}
	}
	return append(paths, candidate)
}

func findOrquestradorDir() string {
	dirs := findOrquestradorDirs()
	if len(dirs) == 0 {
		return ""
	}
	return dirs[0]
}

func (c *MaestroClient) checkAvailability() {
	if c.maestroBin == "" {
		// A local .orquestrador/ skills folder is only a catalog, not a
		// running Maestro executor or proof that the external Bridge works.
		// Catalog() can still expose local skills independently.
		c.status = MaestroStatus{
			Available: false,
			Mode:      MaestroOff,
			Error:     "Maestro executable unavailable; local skills are not an executor",
			LastCheck: time.Now(),
		}
		return
	}

	// Try to get capabilities / version.
	cap, err := c.queryCapabilities()
	if err != nil {
		c.status = MaestroStatus{
			Available: false,
			Mode:      MaestroOff,
			Error:     err.Error(),
			LastCheck: time.Now(),
		}
		return
	}

	c.status = MaestroStatus{
		Available:    true,
		Mode:         MaestroAssist,
		Capabilities: cap,
		LastCheck:    time.Now(),
	}
}

func (c *MaestroClient) queryCapabilitiesFromDir(orqDir string) *MaestroCapability {
	var skillDescs []MaestroSkillDesc
	manifestPath := filepath.Join(orqDir, "SKILLS_MANIFEST.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		var parsed struct {
			Skills map[string]struct {
				Name        string   `json:"name"`
				Description string   `json:"description"`
				Category    string   `json:"category"`
				Risk        string   `json:"risk"`
				Triggers    []string `json:"triggers"`
				Aliases     []string `json:"aliases"`
			} `json:"skills"`
		}
		if err := json.Unmarshal(data, &parsed); err == nil && len(parsed.Skills) > 0 {
			for s, meta := range parsed.Skills {
				name := meta.Name
				if name == "" {
					name = s
				}
				skillDescs = append(skillDescs, MaestroSkillDesc{
					ID:          s,
					Name:        name,
					Description: meta.Description,
					Category:    meta.Category,
					Risk:        meta.Risk,
					Triggers:    meta.Triggers,
					Aliases:     meta.Aliases,
					Prompt:      readSkillPrompt(orqDir, s),
				})
			}
		}
	}
	if len(skillDescs) == 0 {
		skillsDir := filepath.Join(orqDir, "skills")
		if entries, err := os.ReadDir(skillsDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					id := entry.Name()
					skillDescs = append(skillDescs, MaestroSkillDesc{
						ID:          id,
						Name:        id,
						Description: "",
						Category:    "custom",
						Prompt:      readSkillPrompt(orqDir, id),
					})
				}
			}
		}
	}
	sort.Slice(skillDescs, func(i, j int) bool {
		return skillDescs[i].ID < skillDescs[j].ID
	})
	return &MaestroCapability{
		Version:   "0.2.4",
		Modes:     []string{"OFF", "ASSIST", "ORCHESTRATE"},
		Skills:    skillDescs,
		Gates:     []string{},
		Processes: []string{},
	}
}

func (c *MaestroClient) queryCapabilitiesFromDirs(dirs []string) (*MaestroCapability, error) {
	merged := make(map[string]MaestroSkillDesc)
	// Discover global first and active profile last so profile metadata can
	// intentionally override a canonical skill without hiding global skills.
	for i := len(dirs) - 1; i >= 0; i-- {
		cap := c.queryCapabilitiesFromDir(dirs[i])
		if cap == nil {
			continue
		}
		for _, skill := range cap.Skills {
			merged[skill.ID] = skill
		}
	}
	if len(merged) == 0 {
		return nil, fmt.Errorf("no Maestro skills found")
	}
	skills := make([]MaestroSkillDesc, 0, len(merged))
	for _, skill := range merged {
		skills = append(skills, skill)
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].ID < skills[j].ID })
	return &MaestroCapability{Version: "0.2.4", Modes: []string{"OFF", "ASSIST", "ORCHESTRATE"}, Skills: skills, Gates: []string{}, Processes: []string{}}, nil
}

func readSkillPrompt(orqDir, skillID string) string {
	path := filepath.Join(orqDir, "skills", skillID, "SKILL.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (c *MaestroClient) queryCapabilities() (*MaestroCapability, error) {
	if c.maestroBin == "" {
		return nil, fmt.Errorf("no maestro binary")
	}
	workspace, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("maestro Bridge project path unavailable: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":1}}` + "\n"
	cmd := executil.CommandContext(ctx, c.maestroBin, "bridge", "--stdio", "--project-path", workspace)
	cmd.Stdin = strings.NewReader(request)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("maestro Bridge v1 unavailable: %w", err)
	}
	var reply struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  struct {
			ProtocolVersion int `json:"protocolVersion"`
			ServerInfo      struct {
				Version string `json:"version"`
			} `json:"serverInfo"`
			Capabilities struct {
				ProjectContext    bool `json:"projectContext"`
				ContextBrief      bool `json:"contextBrief"`
				PlansValidate     bool `json:"plansValidate"`
				ProjectCompose    bool `json:"projectCompose"`
				PlansRoutePreview bool `json:"plansRoutePreview"`
				RunsObserve       bool `json:"runsObserve"`
				SubmissionsRead   bool `json:"runsSubmissionsRead"`
				SubmissionsPoll   bool `json:"runsSubmissionsPoll"`
				SubmissionsCancel bool `json:"runsSubmissionsCancel"`
				RunsSubmit        bool `json:"runsSubmit"`
				Memory            struct {
					Read  bool `json:"read"`
					Write bool `json:"write"`
				} `json:"memory"`
			} `json:"capabilities"`
		} `json:"result"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out), &reply); err != nil ||
		reply.JSONRPC != "2.0" || reply.ID != 1 || len(reply.Error) > 0 || reply.Result.ProtocolVersion != 1 {
		return nil, fmt.Errorf("maestro Bridge initialize returned an invalid protocol v1 contract")
	}
	bridge := reply.Result.Capabilities
	if !bridge.ProjectContext && !bridge.ContextBrief && !bridge.PlansValidate {
		return nil, fmt.Errorf("maestro Bridge v1 exposes no supported Nexus integration methods")
	}
	return &MaestroCapability{
		Version:          "bridge-v1",
		InstalledVersion: NormalizeMaestroVersion(reply.Result.ServerInfo.Version),
		Modes:            []string{"OFF", "ASSIST"},
		Bridge: &MaestroBridgeCapabilities{
			ProtocolVersion:   reply.Result.ProtocolVersion,
			ProjectContext:    bridge.ProjectContext,
			ContextBrief:      bridge.ContextBrief,
			PlansValidate:     bridge.PlansValidate,
			ProjectCompose:    bridge.ProjectCompose,
			PlansRoutePreview: bridge.PlansRoutePreview,
			RunsObserve:       bridge.RunsObserve,
			SubmissionsRead:   bridge.SubmissionsRead,
			SubmissionsPoll:   bridge.SubmissionsPoll,
			SubmissionsCancel: bridge.SubmissionsCancel,
			RunsSubmit:        bridge.RunsSubmit,
			MemoryRead:        bridge.Memory.Read,
			MemoryWrite:       bridge.Memory.Write,
		},
		Skills: []MaestroSkillDesc{}, Gates: []string{}, Processes: []string{},
	}, nil
}

// Status returns the current Maestro integration status.
func (c *MaestroClient) Status() MaestroStatus {
	return c.status
}

// Catalog returns the merged operational catalog plus the local Maestro
// library. No network lookup or installation is performed here. Results are
// cached for catalogCacheTTL to avoid redundant disk reads within a single
// interactive session.
func (c *MaestroClient) Catalog() SkillCatalog {
	globalCatalogCache.mu.RLock()
	if globalCatalogCache.catalog != nil && time.Now().Before(globalCatalogCache.expiresAt) {
		result := *globalCatalogCache.catalog
		globalCatalogCache.mu.RUnlock()
		return result
	}
	globalCatalogCache.mu.RUnlock()

	groups := make([][]CatalogSkill, 0)
	for i, dir := range findOrquestradorDirs() {
		cap := c.queryCapabilitiesFromDir(dir)
		if cap == nil {
			continue
		}
		source := SkillSourceCommunity
		if i == 0 {
			source = SkillSourceCanonical
		}
		availability := SkillSynchronizable
		if source == SkillSourceCanonical {
			availability = SkillAvailable
		}
		items := make([]CatalogSkill, 0, len(cap.Skills))
		for _, skill := range cap.Skills {
			items = append(items, CatalogSkill{MaestroSkillDesc: skill, Source: source, Availability: availability, Mode: "task", Root: dir, Contract: skill.Prompt})
		}
		groups = append(groups, items)
	}
	result := MergeSkillCatalog(groups...)

	globalCatalogCache.mu.Lock()
	globalCatalogCache.catalog = &result
	globalCatalogCache.expiresAt = time.Now().Add(catalogCacheTTL)
	globalCatalogCache.mu.Unlock()

	return result
}

// CatalogSkill returns a validated skill contract by ID, including skills
// that can only be attached to this task and are not globally installed.
func (c *MaestroClient) CatalogSkill(id string) (CatalogSkill, bool) {
	catalog := c.Catalog()
	for _, skill := range catalog.Library {
		if skill.ID == strings.TrimSpace(id) {
			return skill, true
		}
	}
	return CatalogSkill{}, false
}

// ListSkills returns all available Maestro skill names.
func (c *MaestroClient) ListSkills(ctx context.Context) ([]string, error) {
	if c.status.Capabilities != nil {
		return c.status.Capabilities.SkillIDs(), nil
	}
	return nil, nil
}

// GetAdvice requests recommendations from Maestro for the given context.
func (c *MaestroClient) GetAdvice(ctx AdviceContext, intent string) (*AdviceResponse, error) {
	lifecycle := normalizeMaestroLifecycle(ctx.Lifecycle)
	if !c.status.Available || c.maestroBin == "" {
		return &AdviceResponse{
			Version: MaestroVersion, Mode: MaestroOff, Lifecycle: lifecycle, Degraded: true,
		}, fmt.Errorf("maestro unavailable (MAESTRO_DEGRADED)")
	}
	if c.status.Capabilities == nil || c.status.Capabilities.Contracts.Advice != "1.0.0" {
		return &AdviceResponse{
			Version: MaestroVersion, Mode: MaestroOff, Lifecycle: lifecycle, Degraded: true,
		}, fmt.Errorf("maestro advice contract v1 unavailable (MAESTRO_DEGRADED)")
	}

	// 1. Try CLI advise command if supported
	req := AdviceRequest{
		Version: MaestroVersion, Context: ctx, Intent: intent, Scope: "project", Lifecycle: lifecycle,
	}
	if err := sanitizeMaestroAdviceRequest(&req); err != nil {
		return &AdviceResponse{
			Version: MaestroVersion, Mode: MaestroOff, Lifecycle: lifecycle, Degraded: true,
		}, fmt.Errorf("refusing unsafe Maestro advice request: %w", err)
	}
	reqBytes, _ := json.Marshal(req)
	adviseCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmdAdvise := executil.CommandContext(adviseCtx, c.maestroBin, "advise", "--json")
	cmdAdvise.Stdin = stringToReader(reqBytes)
	if out, err := cmdAdvise.Output(); err == nil {
		var resp AdviceResponse
		if err := json.Unmarshal(out, &resp); err == nil && strings.TrimSpace(resp.Version) != "" {
			if resp.Mode != MaestroOff && resp.Mode != MaestroAssist && resp.Mode != MaestroOrchestrate {
				resp.Mode = MaestroOff
				resp.Degraded = true
			} else if resp.Lifecycle == "" || normalizeMaestroLifecycle(resp.Lifecycle) != lifecycle {
				resp.Mode = MaestroOff
				resp.Degraded = true
			} else if resp.Mode == MaestroOff && len(resp.Required)+len(resp.Recommended)+len(resp.Optional) > 0 {
				resp.Mode = MaestroOff
				resp.Degraded = true
			} else {
				return &resp, nil
			}
		}
	}

	// A failed/malformed advise command means the Maestro contract is unavailable.
	// Do not synthesize skill IDs, gates or process advice inside Nexus.
	version := MaestroVersion
	if c.status.Capabilities != nil && c.status.Capabilities.Version != "" {
		version = c.status.Capabilities.Version
	}
	return &AdviceResponse{
		Version: version, Mode: MaestroOff, Lifecycle: lifecycle, Degraded: true,
	}, fmt.Errorf("maestro advise unavailable or returned an invalid contract (MAESTRO_DEGRADED)")
}

func sanitizeMaestroAdviceRequest(req *AdviceRequest) error {
	if req == nil {
		return fmt.Errorf("maestro advice request is required")
	}
	trimmedIntent := strings.TrimSpace(req.Intent)
	if trimmedIntent == "" || len(trimmedIntent) > 4096 {
		return fmt.Errorf("maestro advice intent must contain 1 to 4096 bytes")
	}
	if LooksLikeSecret(trimmedIntent) {
		return fmt.Errorf("refusing secret-like Maestro advice intent")
	}
	req.Intent = trimmedIntent
	for name, value := range map[string]string{
		"project id":   req.Context.ProjectID,
		"agent id":     req.Context.AgentID,
		"agent status": req.Context.AgentStatus,
		"provider":     req.Context.Provider,
		"profile":      req.Context.Profile,
	} {
		if len(value) > 256 || LooksLikeSecret(value) {
			return fmt.Errorf("refusing unsafe Maestro advice %s", name)
		}
	}
	return nil
}

func (c *MaestroClient) Verify(ctx context.Context, req MaestroVerifyRequest) (*MaestroVerifyResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if req.Version == "" {
		req.Version = MaestroVersion
	}
	req.Lifecycle = MaestroLifecycleVerify
	if err := sanitizeMaestroVerifyRequest(&req); err != nil {
		return &MaestroVerifyResponse{
			Version: req.Version, Lifecycle: MaestroLifecycleVerify, Passed: false, Degraded: true,
		}, err
	}
	if c == nil || !c.status.Available || c.maestroBin == "" {
		return &MaestroVerifyResponse{
			Version: req.Version, Lifecycle: MaestroLifecycleVerify, Passed: false, Degraded: true,
		}, fmt.Errorf("maestro unavailable (MAESTRO_DEGRADED)")
	}
	if c.status.Capabilities == nil || c.status.Capabilities.Contracts.Verification != "1.0.0" {
		return &MaestroVerifyResponse{
			Version: req.Version, Lifecycle: MaestroLifecycleVerify, Passed: false, Degraded: true,
		}, fmt.Errorf("maestro verification contract v1 unavailable (MAESTRO_DEGRADED)")
	}

	raw, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal Maestro verify request: %w", err)
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := executil.CommandContext(verifyCtx, c.maestroBin, "verify", "--json")
	cmd.Stdin = stringToReader(raw)
	out, err := cmd.Output()
	if err != nil {
		return &MaestroVerifyResponse{
			Version: req.Version, Lifecycle: MaestroLifecycleVerify, Passed: false, Degraded: true,
		}, fmt.Errorf("maestro verify unavailable or failed (MAESTRO_DEGRADED): %w", err)
	}
	var resp MaestroVerifyResponse
	if err := json.Unmarshal(out, &resp); err != nil || strings.TrimSpace(resp.Version) == "" || resp.Lifecycle != MaestroLifecycleVerify || resp.Degraded || (resp.Passed && len(resp.RequiredActions) > 0) || (!resp.Passed && len(resp.RequiredActions) == 0) {
		return &MaestroVerifyResponse{
			Version: req.Version, Lifecycle: MaestroLifecycleVerify, Passed: false, Degraded: true,
		}, fmt.Errorf("maestro verify returned an invalid contract (MAESTRO_DEGRADED)")
	}
	return &resp, nil
}

func sanitizeMaestroVerifyRequest(req *MaestroVerifyRequest) error {
	if req == nil {
		return fmt.Errorf("maestro verify request is required")
	}
	if req.Version != MaestroVersion {
		return fmt.Errorf("unsupported Maestro verify request version")
	}
	clean := func(values []string, maxItems, maxLen int) ([]string, error) {
		if len(values) > maxItems {
			return nil, fmt.Errorf("maestro verify input exceeds %d items", maxItems)
		}
		out := make([]string, 0, len(values))
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			if len(value) > maxLen {
				return nil, fmt.Errorf("maestro verify input item exceeds %d bytes", maxLen)
			}
			if LooksLikeSecret(value) {
				return nil, fmt.Errorf("refusing secret-like Maestro verify input")
			}
			out = append(out, value)
		}
		return out, nil
	}
	var err error
	if req.ChangedPaths, err = clean(req.ChangedPaths, 256, 1024); err != nil {
		return err
	}
	if req.Checks, err = clean(req.Checks, 128, 2048); err != nil {
		return err
	}
	if req.EvidenceRefs, err = clean(req.EvidenceRefs, 256, 2048); err != nil {
		return err
	}
	if req.RiskSignals, err = clean(req.RiskSignals, 128, 2048); err != nil {
		return err
	}
	if LooksLikeSecret(req.ProjectID) || LooksLikeSecret(req.MissionID) {
		return fmt.Errorf("refusing secret-like Maestro verify identifiers")
	}
	return nil
}

func normalizeMaestroLifecycle(value MaestroLifecycle) MaestroLifecycle {
	switch MaestroLifecycle(strings.ToUpper(strings.TrimSpace(string(value)))) {
	case MaestroLifecyclePlan:
		return MaestroLifecyclePlan
	case MaestroLifecycleRecovery:
		return MaestroLifecycleRecovery
	case MaestroLifecycleVerify:
		return MaestroLifecycleVerify
	default:
		return MaestroLifecycleTask
	}
}

func stringToReader(b []byte) *stringReader {
	return &stringReader{data: b, pos: 0}
}

type stringReader struct {
	data []byte
	pos  int
}

func (r *stringReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
