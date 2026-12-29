package spec

import (
	sdkprovider "github.com/IAPro-Community/IAPro-SDK/providers/spec"
	"reflect"
	"sort"
	"testing"
)

type contractSnapshot struct {
	ID                  string             `json:"id"`
	BinaryCandidates    []string           `json:"binary_candidates"`
	EnvKeys             []string           `json:"env_keys"`
	EnvDelete           []string           `json:"env_delete"`
	Kickoff             []string           `json:"kickoff"`
	Resume              []string           `json:"resume"`
	AutoApproval        []string           `json:"auto_approval"`
	ReviewMode          []string           `json:"review_mode"`
	AutonomousIsolation IsolationGuarantee `json:"autonomous_isolation"`
	ReviewIsolation     IsolationGuarantee `json:"review_isolation"`
	Quota               QuotaSource        `json:"quota"`
	KnownVersions       []string           `json:"known_versions"`
}

// The upstream SDK owns the golden files. Check the observable contract after
// Nexus applies its environment injection, including the complete key set.
func TestContractGoldens(t *testing.T) {
	for _, base := range sdkprovider.All() {
		t.Run(base.ID, func(t *testing.T) {
			got := snapshotOf(MustGet(base.ID))
			want := snapshotOf(Spec{Spec: base})
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("host contract drift: got %+v, SDK %+v", got, want)
			}
		})
	}
}

func snapshotOf(s Spec) contractSnapshot {
	env := s.EnvKeys("{home}", "{binDir}", "{profile}")
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	deleteKeys := append([]string(nil), s.EnvDelete...)
	sort.Strings(deleteKeys)
	kickoff := []string{}
	if s.Kickoff != nil {
		kickoff = s.Kickoff("{prompt}")
	}
	resume := []string{}
	if s.Resume != nil {
		resume = s.Resume("{session}")
	}
	return contractSnapshot{
		ID:                  s.ID,
		BinaryCandidates:    append([]string(nil), s.BinaryCandidates...),
		EnvKeys:             keys,
		EnvDelete:           deleteKeys,
		Kickoff:             kickoff,
		Resume:              resume,
		AutoApproval:        append([]string(nil), s.AutoApproval...),
		ReviewMode:          append([]string(nil), s.ReviewMode...),
		AutonomousIsolation: s.AutonomousIsolationLevel(),
		ReviewIsolation:     s.ReviewIsolationLevel(),
		Quota:               s.Quota,
		KnownVersions:       append([]string(nil), s.KnownVersions...),
	}
}
