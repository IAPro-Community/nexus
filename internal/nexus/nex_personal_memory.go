package nexus

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

var ErrInvalidNexPersonalMemory = errors.New("memory key and value are required")

const (
	nexPersonalScope             = "@personal"
	nexPersonalMemoryMaxEntries  = 100
	nexPersonalMemoryMaxKeyChars = 96
	nexPersonalMemoryMaxValChars = 500
)

type NexPersonalMemoryEntry struct {
	ID         string    `json:"id"`
	Key        string    `json:"key"`
	Value      string    `json:"value"`
	Scope      string    `json:"scope"`
	Provenance string    `json:"provenance"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type nexPersonalMemoryDisk struct {
	Entries []NexPersonalMemoryEntry `json:"entries"`
}

// NexPersonalMemoryStore stores user-approved @personal facts separately from
// project semantic memory and Maestro ledgers, redacting secrets before write.
type NexPersonalMemoryStore struct {
	mu       sync.Mutex
	filePath string
	entries  map[string]NexPersonalMemoryEntry
}

func NewNexPersonalMemoryStore(filePath string) *NexPersonalMemoryStore {
	if strings.TrimSpace(filePath) == "" {
		dataDir, err := config.DataDir()
		if err != nil || strings.TrimSpace(dataDir) == "" {
			dataDir = filepath.Join(os.TempDir(), "iapro-nexus")
		}
		filePath = filepath.Join(dataDir, "nex-personal-memory.json")
	}
	st := &NexPersonalMemoryStore{
		filePath: filePath,
		entries:  make(map[string]NexPersonalMemoryEntry),
	}
	st.loadLocked()
	return st
}

func (s *NexPersonalMemoryStore) loadLocked() {
	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		return
	}
	var disk nexPersonalMemoryDisk
	if err := json.Unmarshal(raw, &disk); err != nil {
		return
	}
	for _, entry := range disk.Entries {
		if strings.TrimSpace(entry.ID) == "" || strings.TrimSpace(entry.Key) == "" {
			continue
		}
		entry.Scope = nexPersonalScope
		s.entries[entry.ID] = entry
	}
}

// commitLocked publishes a new snapshot only after the file replacement
// succeeds. Readers and the assistant summary always see the same facts.
func (s *NexPersonalMemoryStore) commitLocked(next map[string]NexPersonalMemoryEntry) error {
	if strings.TrimSpace(s.filePath) == "" {
		s.entries = next
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}
	list := sortedPersonalMemory(next)
	raw, err := json.MarshalIndent(nexPersonalMemoryDisk{Entries: list}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.filePath); err != nil {
		return err
	}
	s.entries = next
	return nil
}

func sortedPersonalMemory(entries map[string]NexPersonalMemoryEntry) []NexPersonalMemoryEntry {
	out := make([]NexPersonalMemoryEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func randomMemoryID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "mem-" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("mem-%d", time.Now().UnixNano())
}

func trimValidUTF8(s string, maxChars int) string {
	s = strings.TrimSpace(s)
	if maxChars <= 0 || len(s) <= maxChars {
		return s
	}
	return strings.TrimSpace(strings.ToValidUTF8(s[:maxChars], ""))
}

func (s *NexPersonalMemoryStore) List() []NexPersonalMemoryEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sortedPersonalMemory(s.entries)
}

func (s *NexPersonalMemoryStore) Upsert(key, value, provenance string, now time.Time) (NexPersonalMemoryEntry, error) {
	cleanKey := trimValidUTF8(security.Redact(key), nexPersonalMemoryMaxKeyChars)
	cleanVal := trimValidUTF8(security.Redact(value), nexPersonalMemoryMaxValChars)
	if cleanKey == "" || cleanVal == "" {
		return NexPersonalMemoryEntry{}, ErrInvalidNexPersonalMemory
	}
	if provenance != "assistant_approved" {
		provenance = "user_explicit"
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	next := maps.Clone(s.entries)
	for id, existing := range next {
		if strings.EqualFold(existing.Key, cleanKey) {
			existing.Key = cleanKey
			existing.Value = cleanVal
			existing.Provenance = provenance
			existing.UpdatedAt = now
			next[id] = existing
			if err := s.commitLocked(next); err != nil {
				return NexPersonalMemoryEntry{}, err
			}
			return existing, nil
		}
	}

	if len(s.entries) >= nexPersonalMemoryMaxEntries {
		sorted := sortedPersonalMemory(s.entries)
		oldest := sorted[len(sorted)-1]
		delete(next, oldest.ID)
	}

	entry := NexPersonalMemoryEntry{
		ID:         randomMemoryID(),
		Key:        cleanKey,
		Value:      cleanVal,
		Scope:      nexPersonalScope,
		Provenance: provenance,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	next[entry.ID] = entry
	if err := s.commitLocked(next); err != nil {
		return NexPersonalMemoryEntry{}, err
	}
	return entry, nil
}

// Delete retains the bool API for callers that only need confirmed removal.
func (s *NexPersonalMemoryStore) Delete(id string) bool {
	deleted, _ := s.DeleteWithError(id)
	return deleted
}

// DeleteWithError distinguishes a missing fact from a failed disk write.
func (s *NexPersonalMemoryStore) DeleteWithError(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id = strings.TrimSpace(id)
	if _, ok := s.entries[id]; !ok {
		return false, nil
	}
	next := maps.Clone(s.entries)
	delete(next, id)
	if err := s.commitLocked(next); err != nil {
		return false, err
	}
	return true, nil
}

func (s *NexPersonalMemoryStore) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commitLocked(make(map[string]NexPersonalMemoryEntry))
}

func (s *NexPersonalMemoryStore) BoundedSummary(maxChars int) string {
	s.mu.Lock()
	list := sortedPersonalMemory(s.entries)
	s.mu.Unlock()
	if len(list) == 0 || maxChars <= 0 {
		return ""
	}
	var b strings.Builder
	for _, entry := range list {
		line := entry.Key + ": " + entry.Value
		if b.Len() > 0 {
			line = " | " + line
		}
		if b.Len()+len(line) > maxChars {
			break
		}
		b.WriteString(line)
	}
	return b.String()
}
