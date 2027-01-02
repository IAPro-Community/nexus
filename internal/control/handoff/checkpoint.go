package handoff

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/executil"
)

// WorkCheckpoint encapsulates a structured, bounded, and redacted snapshot of active work.
type WorkCheckpoint struct {
	SchemaVersion   int                `json:"schema_version"`
	CheckpointID    string             `json:"checkpoint_id"`
	SourceRuntimeID string             `json:"source_runtime_id"`
	SourceProvider  string             `json:"source_provider"`
	SourceProfile   string             `json:"source_profile"`
	SourceSessionID string             `json:"source_session_id,omitempty"`
	SourceModel     string             `json:"source_model,omitempty"`
	Workspace       string             `json:"workspace"`
	Goal            string             `json:"goal,omitempty"`
	GitBranch       string             `json:"git_branch,omitempty"`
	GitStatus       string             `json:"git_status,omitempty"`
	GitDiffStat     string             `json:"git_diff_stat,omitempty"`
	ChangedFiles    []string           `json:"changed_files,omitempty"`
	Decisions       []string           `json:"decisions,omitempty"`
	PendingTasks    []string           `json:"pending_tasks,omitempty"`
	Tests           []string           `json:"tests,omitempty"`
	Errors          []string           `json:"errors,omitempty"`
	Commands        []string           `json:"commands,omitempty"`
	MaestroContext  MaestroContextPack `json:"maestro_context,omitempty"`
	// Pack is the typed handoff state a successor reads before the transcript:
	// objective, decisions, constraints, files, tests, pending items and the
	// terminal criterion. It is bounded and labeled when tests were not run.
	Pack      *HandoffPack `json:"pack,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
}

// MaestroContextPack records the durable project documents that a target
// runtime must rehydrate. The target reads the files in the same workspace;
// digests make stale or partial context visible.
type MaestroContextPack struct {
	ReadOrder []string             `json:"read_order,omitempty"`
	Files     []MaestroContextFile `json:"files,omitempty"`
}

type MaestroContextFile struct {
	Path       string    `json:"path"`
	Status     string    `json:"status"`
	SHA256     string    `json:"sha256,omitempty"`
	Bytes      int       `json:"bytes,omitempty"`
	ObservedAt time.Time `json:"observed_at"`
}

var maestroContextReadOrder = []string{
	"DEV/INDEX.md",
	"DEV/HANDOFF.md",
	"DEV/CONTEXT.md",
	"DEV/SPECS/ACTIVE.md",
	"DEV/VERIFY.md",
}

// LineageRecord tracks handoff relationships across runtimes and session IDs.
type LineageRecord struct {
	LineageID               string    `json:"lineage_id"`
	SourceRuntimeID         string    `json:"source_runtime_id"`
	SourceProviderSessionID string    `json:"source_provider_session_id,omitempty"`
	TargetRuntimeID         string    `json:"target_runtime_id"`
	TargetProviderSessionID string    `json:"target_provider_session_id,omitempty"`
	Type                    string    `json:"type"` // "ACCOUNT_HANDOFF" | "CONTEXT_HANDOFF"
	CreatedAt               time.Time `json:"created_at"`
	CheckpointID            string    `json:"checkpoint_id,omitempty"`
	// ProofLevel is the strongest continuity evidence the resume actually
	// produced. Empty on records written before levels existed; never inferred
	// as verified.
	ProofLevel string `json:"proof_level,omitempty"`
	// BindingConfidence records whether the provider reported the session id
	// (confirmed) or a filesystem scan guessed it (inferred).
	BindingConfidence string `json:"binding_confidence,omitempty"`
}

// CaptureWorkCheckpoint captures bounded workspace metadata with universal redaction.
func CaptureWorkCheckpoint(workspace, sourceRuntimeID, sourceProvider, sourceProfile, sourceSessionID, sourceModel, goal string) WorkCheckpoint {
	id := fmt.Sprintf("cp-%s-%d", sourceProvider, time.Now().UnixNano())
	cp := WorkCheckpoint{
		SchemaVersion:   4,
		CheckpointID:    id,
		SourceRuntimeID: sourceRuntimeID,
		SourceProvider:  sourceProvider,
		SourceProfile:   sourceProfile,
		SourceSessionID: sourceSessionID,
		SourceModel:     sourceModel,
		Workspace:       security.Redact(workspace),
		Goal:            security.Redact(goal),
		CreatedAt:       time.Now(),
	}
	cp.MaestroContext = captureMaestroContext(workspace)

	gitCtx, gitCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer gitCancel()

	// 1. Bounded git branch
	if out, err := executil.GitCommandContext(gitCtx, "git", "-C", workspace, "rev-parse", "--abbrev-ref", "HEAD").Output(); err == nil {
		cp.GitBranch = security.Redact(strings.TrimSpace(string(out)))
	}

	// 2. Bounded git status (up to 50 files)
	if out, err := executil.GitCommandContext(gitCtx, "git", "-C", workspace, "status", "--short").Output(); err == nil {
		rawStatus := string(out)
		cp.GitStatus = security.Redact(rawStatus)

		lines := strings.Split(rawStatus, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if len(line) > 3 {
				cp.ChangedFiles = append(cp.ChangedFiles, security.Redact(strings.TrimSpace(line[3:])))
				if len(cp.ChangedFiles) >= 50 {
					break
				}
			}
		}
	}

	// 3. Bounded git diff stat (max 20 KB)
	if out, err := executil.GitCommandContext(gitCtx, "git", "-C", workspace, "diff", "--stat").Output(); err == nil {
		diffStat := string(out)
		if len(diffStat) > 20*1024 {
			diffStat = diffStat[:20*1024] + "\n... (truncated diff stat)"
		}
		cp.GitDiffStat = security.Redact(diffStat)
	}

	// The typed pack mirrors what this checkpoint actually observed. It never
	// claims test evidence: the capture did not run any gate.
	cp.Pack = &HandoffPack{
		SchemaVersion:   HandoffPackSchemaVersion,
		PackID:          "pack-" + id,
		SourceProvider:  sourceProvider,
		SourceRuntimeID: sourceRuntimeID,
		SourceSessionID: sourceSessionID,
		Objective:       security.Redact(goal),
		Files:           append([]string(nil), cp.ChangedFiles...),
		Decisions:       append([]string(nil), cp.Decisions...),
		Pending:         append([]string(nil), cp.PendingTasks...),
		Tests:           append([]string(nil), cp.Tests...),
		VerifiedTests:   false,
		CreatedAt:       cp.CreatedAt,
	}

	return cp
}

func captureMaestroContext(workspace string) MaestroContextPack {
	pack := MaestroContextPack{ReadOrder: append([]string(nil), maestroContextReadOrder...)}
	now := time.Now().UTC()
	for _, relative := range maestroContextReadOrder {
		entry := MaestroContextFile{Path: relative, Status: "MISSING", ObservedAt: now}
		path := filepath.Join(workspace, filepath.FromSlash(relative))
		info, err := os.Stat(path)
		if err != nil {
			pack.Files = append(pack.Files, entry)
			continue
		}
		if !info.Mode().IsRegular() {
			entry.Status = "NOT_REGULAR"
			pack.Files = append(pack.Files, entry)
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			entry.Status = "UNREADABLE"
			pack.Files = append(pack.Files, entry)
			continue
		}
		digest := sha256.Sum256(content)
		entry.Status = "PRESENT"
		entry.SHA256 = hex.EncodeToString(digest[:])
		entry.Bytes = len(content)
		pack.Files = append(pack.Files, entry)
	}
	return pack
}

// SaveCheckpoint writes the checkpoint to persistent storage.
func SaveCheckpoint(cp WorkCheckpoint) (string, error) {
	if !config.IsPathElement(cp.CheckpointID) {
		return "", fmt.Errorf("invalid checkpoint ID %q", cp.CheckpointID)
	}
	dataDir, err := config.DataDir()
	if err != nil {
		dataDir = filepath.Join(os.TempDir(), "ai-control")
	}
	cpDir := filepath.Join(dataDir, "checkpoints")
	_ = os.MkdirAll(cpDir, 0700)

	file := filepath.Join(cpDir, fmt.Sprintf("%s.json", cp.CheckpointID))
	data, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return "", err
	}
	tmpFile := file + ".tmp"
	if err := os.WriteFile(tmpFile, append(data, '\n'), 0600); err != nil {
		return "", err
	}
	if err := os.Rename(tmpFile, file); err != nil {
		os.Remove(tmpFile)
		return "", err
	}
	return file, nil
}

// RecordLineage appends a lineage entry to persistent records.
func RecordLineage(rec LineageRecord) error {
	if !config.IsPathElement(rec.LineageID) {
		return fmt.Errorf("invalid lineage ID %q", rec.LineageID)
	}
	dataDir, err := config.DataDir()
	if err != nil {
		dataDir = filepath.Join(os.TempDir(), "ai-control")
	}
	lineageDir := filepath.Join(dataDir, "lineage")
	_ = os.MkdirAll(lineageDir, 0700)

	file := filepath.Join(lineageDir, fmt.Sprintf("%s.json", rec.LineageID))
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	tmpFile := file + ".tmp"
	if err := os.WriteFile(tmpFile, append(data, '\n'), 0600); err != nil {
		return err
	}
	if err := os.Rename(tmpFile, file); err != nil {
		os.Remove(tmpFile)
		return err
	}
	return nil
}
