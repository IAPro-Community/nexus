package nexus

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

const (
	NexActionStatusApproved    = "APPROVED"
	NexActionStatusProposed    = "PROPOSED"
	NexActionStatusDenied      = "DENIED"
	NexActionStatusExecuted    = "EXECUTED"
	NexActionStatusFailed      = "FAILED"
	NexActionStatusUnavailable = "UNAVAILABLE"
	NexReadMaestroSubmission   = "read_maestro_submission"
	NexCancelMaestroSubmission = "cancel_maestro_submission"

	nexActionMaxReceipts = 200
)

var (
	ErrNexActionForbidden = errors.New("nex action forbidden")
	ErrNexActionUnknown   = errors.New("nex action unknown")
	ErrNexReceiptUnknown  = errors.New("nex action receipt unknown")
)

type NexActionSpec struct {
	ID                   string `json:"id"`
	Risk                 string `json:"risk"`
	RequiresConfirmation bool   `json:"requires_confirmation"`
	Owner                string `json:"owner"`
}

var nexActionCatalog = []NexActionSpec{
	{ID: "read_hud_summary", Risk: "read", RequiresConfirmation: false, Owner: "nexus.hud"},
	{ID: "read_model_catalog", Risk: "read", RequiresConfirmation: false, Owner: "nexus.model_watch"},
	{ID: "ack_capacity_alert", Risk: "mutate", RequiresConfirmation: true, Owner: "nexus.capacity"},
	{ID: "snooze_capacity_alert", Risk: "mutate", RequiresConfirmation: true, Owner: "nexus.capacity"},
	{ID: "open_nexus_surface", Risk: "navigation", RequiresConfirmation: true, Owner: "nexus.ui"},
	{ID: "delegate_agent_task", Risk: "delegate", RequiresConfirmation: true, Owner: "nexus.agents"},
	{ID: NexReadMaestroSubmission, Risk: "read", RequiresConfirmation: false, Owner: "maestro"},
	{ID: NexCancelMaestroSubmission, Risk: "mutate", RequiresConfirmation: true, Owner: "maestro"},
}

var nexForbiddenActions = map[string]struct{}{
	"shell": {}, "exec": {}, "push": {}, "deploy": {}, "delete_repo": {}, "paid_fallback": {},
}

type NexActionReceipt struct {
	ReceiptID   string            `json:"receipt_id"`
	ActionID    string            `json:"action_id"`
	Risk        string            `json:"risk"`
	Owner       string            `json:"owner"`
	Status      string            `json:"status"`
	Summary     string            `json:"summary,omitempty"`
	Params      map[string]string `json:"params,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
	// Stored only on disk. Public copies never expose this session binding.
	BoundSession string `json:"bound_session,omitempty"`
}

type NexActionAuthorization struct {
	SessionID           string
	ConfirmSubmissionID string
}

func (r NexActionReceipt) sessionBinding(sessionID string) string {
	if sessionID == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(r.ReceiptID+"\x00"+sessionID)))
}

func (r NexActionReceipt) visibleTo(sessionID string) bool {
	if r.ActionID == NexReadMaestroSubmission || r.ActionID == NexCancelMaestroSubmission {
		return r.BoundSession != "" && r.BoundSession == r.sessionBinding(sessionID)
	}
	return r.BoundSession == ""
}

func (r NexActionReceipt) publicCopy() NexActionReceipt {
	r.BoundSession = ""
	return r.clone()
}

// NexActionExecutor runs one allowlisted action through its canonical owner
// service and returns the honest resulting status plus a summary.
type NexActionExecutor func(spec NexActionSpec, params map[string]string) (status, summary string)

type nexActionDisk struct {
	Receipts []NexActionReceipt `json:"receipts"`
}

type NexActionService struct {
	mu       sync.Mutex
	filePath string
	receipts []NexActionReceipt
}

func NewNexActionService(filePath string) *NexActionService {
	if strings.TrimSpace(filePath) == "" {
		dataDir, err := config.DataDir()
		if err != nil || strings.TrimSpace(dataDir) == "" {
			dataDir = filepath.Join(os.TempDir(), "iapro-nexus")
		}
		filePath = filepath.Join(dataDir, "nex-action-receipts.json")
	}
	s := &NexActionService{filePath: filePath, receipts: []NexActionReceipt{}}
	if raw, err := os.ReadFile(filePath); err == nil {
		var disk nexActionDisk
		if json.Unmarshal(raw, &disk) == nil && disk.Receipts != nil {
			s.receipts = disk.Receipts
		}
	}
	return s
}

func (s *NexActionService) Catalog() []NexActionSpec {
	out := make([]NexActionSpec, len(nexActionCatalog))
	copy(out, nexActionCatalog)
	return out
}

func (s *NexActionService) Receipts() []NexActionReceipt {
	return s.ReceiptsForSession("")
}

func (s *NexActionService) ReceiptsForSession(sessionID string) []NexActionReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]NexActionReceipt, 0, len(s.receipts))
	for _, receipt := range s.receipts {
		if receipt.visibleTo(sessionID) {
			out = append(out, receipt.publicCopy())
		}
	}
	return out
}

func (r NexActionReceipt) clone() NexActionReceipt {
	r.Params = maps.Clone(r.Params)
	if r.CompletedAt != nil {
		completed := *r.CompletedAt
		r.CompletedAt = &completed
	}
	return r
}

// Keep the in-memory decision consistent with the last persisted receipt.
// Once dispatched, a failed final write must preserve the unknown outcome.
func (s *NexActionService) replaceLocked(index int, receipt NexActionReceipt) error {
	previous := s.receipts[index]
	s.receipts[index] = receipt.clone()
	if err := s.saveLocked(); err != nil {
		s.receipts[index] = previous
		return err
	}
	return nil
}

func (s *NexActionService) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(nexActionDisk{Receipts: s.receipts}, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.filePath), ".nex-receipts-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(raw); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.filePath)
}

func redactParams(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		k = trimValidUTF8(security.Redact(k), 64)
		v = trimValidUTF8(security.Redact(v), 300)
		if k != "" {
			out[k] = v
		}
	}
	return out
}

func lookupNexActionSpec(id string) (NexActionSpec, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if _, bad := nexForbiddenActions[id]; bad {
		return NexActionSpec{}, ErrNexActionForbidden
	}
	for _, spec := range nexActionCatalog {
		if spec.ID == id {
			return spec, nil
		}
	}
	return NexActionSpec{}, ErrNexActionUnknown
}

func (s *NexActionService) Propose(actionID string, params map[string]string, now time.Time) (NexActionReceipt, error) {
	return s.ProposeForSession(actionID, params, now, "")
}

func (s *NexActionService) ProposeForSession(actionID string, params map[string]string, now time.Time, sessionID string) (NexActionReceipt, error) {
	spec, err := lookupNexActionSpec(actionID)
	if err != nil {
		return NexActionReceipt{}, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return NexActionReceipt{}, err
	}
	r := NexActionReceipt{
		ReceiptID: "rcpt-" + hex.EncodeToString(b[:]),
		ActionID:  spec.ID,
		Risk:      spec.Risk,
		Owner:     spec.Owner,
		Status:    NexActionStatusProposed,
		Params:    redactParams(params),
		CreatedAt: now.UTC(),
	}
	if spec.Owner == "maestro" {
		if sessionID == "" || params["project_id"] == "" || params["submission_id"] == "" ||
			params["revision"] == "" || params["status"] == "" || !maps.Equal(r.Params, params) {
			return NexActionReceipt{}, ErrNexActionForbidden
		}
		r.BoundSession = r.sessionBinding(sessionID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previous := s.receipts
	s.receipts = append(s.receipts, r.clone())
	if len(s.receipts) > nexActionMaxReceipts {
		s.receipts = append([]NexActionReceipt{}, s.receipts[len(s.receipts)-nexActionMaxReceipts:]...)
	}
	if err := s.saveLocked(); err != nil {
		s.receipts = previous
		return NexActionReceipt{}, err
	}
	return r.publicCopy(), nil
}

// Confirm is single-use: only a PROPOSED receipt can be decided. A repeated
// confirmation returns the already-final receipt without executing again.
func (s *NexActionService) Confirm(receiptID string, approved bool, exec NexActionExecutor, now time.Time) (NexActionReceipt, error) {
	return s.ConfirmAuthorized(receiptID, approved, exec, now, NexActionAuthorization{})
}

func (s *NexActionService) ConfirmAuthorized(receiptID string, approved bool, exec NexActionExecutor, now time.Time, auth NexActionAuthorization) (NexActionReceipt, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i := range s.receipts {
		if s.receipts[i].ReceiptID == strings.TrimSpace(receiptID) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return NexActionReceipt{}, ErrNexReceiptUnknown
	}
	r := s.receipts[idx].clone()
	if !r.visibleTo(auth.SessionID) {
		return NexActionReceipt{}, ErrNexReceiptUnknown
	}
	if r.Status != NexActionStatusProposed {
		return r.publicCopy(), nil
	}
	if r.ActionID == NexCancelMaestroSubmission && approved {
		if auth.ConfirmSubmissionID == "" || auth.ConfirmSubmissionID != r.Params["submission_id"] {
			return NexActionReceipt{}, ErrNexActionForbidden
		}
	} else if auth.ConfirmSubmissionID != "" {
		return NexActionReceipt{}, ErrNexActionForbidden
	}
	spec, err := lookupNexActionSpec(r.ActionID)
	if err != nil {
		return r.publicCopy(), err
	}
	done := now.UTC()
	switch {
	case !approved:
		r.Status = NexActionStatusDenied
		r.Summary = "denied by user"
	case now.Before(r.CreatedAt) || !now.Before(r.CreatedAt.Add(5*time.Minute)):
		r.Status = NexActionStatusUnavailable
		r.Summary = "proposal expired"
	case exec == nil:
		r.Status = NexActionStatusUnavailable
		r.Summary = "no canonical executor configured"
	default:
		// Persist an uncertain outcome before dispatch. If the process stops
		// after the action, a repeated confirmation cannot run it again.
		pending := r
		pending.Status = NexActionStatusUnavailable
		pending.Summary = "execution outcome unknown"
		if err := s.replaceLocked(idx, pending); err != nil {
			return r.publicCopy(), err
		}
		status, summary := exec(spec, maps.Clone(r.Params))
		switch status {
		case NexActionStatusApproved, NexActionStatusExecuted, NexActionStatusFailed, NexActionStatusUnavailable:
			r.Status = status
		default:
			r.Status = NexActionStatusFailed
		}
		r.Summary = trimValidUTF8(security.Redact(summary), 300)
	}
	r.CompletedAt = &done
	if err := s.replaceLocked(idx, r); err != nil {
		return s.receipts[idx].publicCopy(), fmt.Errorf("persist receipt: %w", err)
	}
	return r.publicCopy(), nil
}
