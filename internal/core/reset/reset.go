// Package reset describes free, banked quota resets, separate from paid
// credits and the scheduled refresh of a provider's usage windows.
package reset

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

type Window struct {
	Kind   string  `json:"kind"`
	Used   float64 `json:"used"`
	Renews int64   `json:"renews,omitempty"`
}

type Grant struct {
	Key     string   `json:"key"` // one-way identifier, never a provider credit ID
	Program string   `json:"program"`
	Count   int      `json:"count"`
	Expires int64    `json:"expires,omitempty"`
	Usable  bool     `json:"usable"`
	Windows []Window `json:"windows"`
}

type Snapshot struct {
	Browser  string   `json:"browser,omitempty"`
	Windows  []Window `json:"windows"`
	Identity string   `json:"identity"` // provider account and organization digest
	Count    int      `json:"count"`
	Grants   []Grant  `json:"grants"`
	Status   string   `json:"status"`
	Allowed  *bool    `json:"allowed,omitempty"`
}

const (
	Ready     = "ready"
	Partial   = "partial"
	Unknown   = "unknown"
	Login     = "login"
	Mismatch  = "identity"
	Used      = "used"
	Refused   = "refused"
	Uncertain = "uncertain"
)

func Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// An empty request ID means read only. The adapter keeps its verified session
// alive across this decision, never switching credentials between read and POST.
type Authorize func(Snapshot) (grantKey, requestID string)
type Probe func(context.Context, model.Profile, Authorize) (Snapshot, string)

func (s Snapshot) Next(now time.Time) *Grant {
	if s.Status != Ready || s.Count <= 0 || s.Identity == "" {
		return nil
	}
	var best *Grant
	for i := range s.Grants {
		g := &s.Grants[i]
		if !g.Usable || g.Count <= 0 || g.Key == "" || (g.Expires != 0 && g.Expires <= now.Unix()) || g.Peak(now) <= 0 {
			continue
		}
		if best == nil || g.Expires != 0 && (best.Expires == 0 || g.Expires < best.Expires) {
			best = g
		}
	}
	return best
}

func (g Grant) Peak(now time.Time) float64 {
	var peak float64
	for _, w := range g.Windows {
		if w.Renews > now.Unix() && w.Used > peak && w.Used <= 100 {
			peak = w.Used
		}
	}
	return peak
}

func (s *Snapshot) Normalize() {
	sort.Slice(s.Grants, func(i, j int) bool { return s.Grants[i].Key < s.Grants[j].Key })
	for _, g := range s.Grants {
		sort.Slice(g.Windows, func(i, j int) bool { return g.Windows[i].Kind < g.Windows[j].Kind })
	}
}
