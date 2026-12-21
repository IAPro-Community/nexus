package tui

// Collection invariants that a single refresh must preserve end to end.

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// A batch captures each profile's generation before fan-out, so a queued
// profile recreated while waiting for a wave slot must never be probed: the
// coordinator would otherwise query the credentials of the new generation.
func TestUsageBatchRevalidatesGenerationBeforeQueuedProbe(t *testing.T) {
	waveSetupEnv(t)
	prov := newWaveProvider("usage-wave-gen")
	waveRegisterProvider(t, prov)
	names := []string{"g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8", "g9"}
	waveSeedProfiles(t, prov.id, names)
	for _, name := range names {
		prov.setBehavior(name, waveBlock)
	}
	profiles := waveProfiles(prov.id, names)

	done := make(chan struct{}, 1)
	go func() {
		_ = refreshAllCmd(profiles, nil, time.Now())()
		close(done)
	}()

	// The first wave fills every slot; the other five profiles wait for one.
	for range 4 {
		select {
		case <-prov.started:
		case <-time.After(2 * time.Second):
			t.Fatal("the first wave did not start")
		}
	}
	// Every queued profile is removed and recreated while it waits, so any
	// later probe would query the credentials of the new generation.
	for _, name := range names {
		removeGenerationProfile(t, prov.id, name)
		seedGenerationProfile(t, prov.id, name, "acct-"+name+"-recreated", "1", "acct-"+name)
	}
	for range 4 {
		prov.release <- struct{}{}
	}

	// Drain every later wave without letting a probe run into its timeout.
	deadline := time.After(5 * time.Second)
finished:
	for {
		select {
		case <-prov.started:
			prov.release <- struct{}{}
		case <-done:
			break finished
		case <-deadline:
			t.Fatal("the batch did not finish after every wave released")
		}
	}
	probed := 0
	for _, name := range names {
		probed += prov.callsFor(name)
	}
	if probed != 4 {
		t.Errorf("probes after the queued profiles were recreated=%d want 4 (only the in-flight wave)", probed)
	}
	for _, name := range names {
		root, err := profile.Root(prov.id, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, statErr := os.Stat(filepath.Join(root, "usage.json")); statErr == nil {
			t.Errorf("profile=%s received probe evidence from the new generation", name)
		}
	}
}

// seedCachedUsageGroups writes a trustworthy multi-group cache for one
// profile. The first percentage lands in the Gemini group, the rest in the
// Claude & GPT group, so a single-group probe removes the earlier group.
func seedCachedUsageGroups(t *testing.T, provider, name string, percents ...float64) {
	t.Helper()
	scope, err := profile.AccountScope(provider, name, "acct-"+name)
	if err != nil {
		t.Fatalf("account scope %s:%s: %v", provider, name, err)
	}
	windows := make([]model.UsageWindow, 0, len(percents))
	for i, percent := range percents {
		value := percent
		group, kind := "gemini", "5h"
		if i > 0 {
			group, kind = "claude_gpt", "weekly"
		}
		windows = append(windows, model.UsageWindow{
			Kind:             kind,
			Group:            group,
			RemainingPercent: &value,
		})
	}
	if err := quota.NewEngine(quota.DefaultTTL).SaveUsageForScope(scope, model.UsageSnapshot{
		ProviderID: provider,
		ProfileID:  name,
		Status:     model.UsageLive,
		Source:     model.SourceOfficialAPI,
		Confidence: model.UsageConfidenceHigh,
		Account:    "acct-" + name,
		FetchedAt:  time.Now(),
		Windows:    windows,
	}); err != nil {
		t.Fatalf("seed cache %s:%s: %v", provider, name, err)
	}
}

// runNonTTYUsage drives RunUnifiedUsage's non-interactive surface through
// replaced stdin/stdout pipes and returns the printed table.
func runNonTTYUsage(t *testing.T, opts UnifiedUsageOptions) string {
	t.Helper()
	previousIn, previousOut := os.Stdin, os.Stdout
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	os.Stdin, os.Stdout = inR, outW
	defer func() {
		os.Stdin, os.Stdout = previousIn, previousOut
		_ = inR.Close()
		_ = inW.Close()
		_ = outR.Close()
	}()
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, outR)
		close(done)
	}()
	if _, runErr := RunUnifiedUsage(opts); runErr != nil {
		t.Fatalf("RunUnifiedUsage non-TTY: %v", runErr)
	}
	_ = outW.Close()
	<-done
	return buf.String()
}

// countUsageLines counts the printed data lines that belong to one profile.
func countUsageLines(out, provider, profile string) int {
	count := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, provider) && strings.Contains(line, profile) {
			count++
		}
	}
	return count
}

// TestNonTTYRefreshDropsReplacedGroupRows reproduces the review finding: the
// non-TTY merge appended all fresh rows at the first old group row and then
// kept the remaining old group rows of the replaced profile.
func TestNonTTYRefreshDropsReplacedGroupRows(t *testing.T) {
	waveSetupEnv(t)
	prov := newWaveProvider("nonttywav")
	waveRegisterProvider(t, prov)
	names := []string{"m1", "m2"}
	waveSeedProfiles(t, prov.id, names)
	// m1 is cached with two model groups; the probe answers with a single
	// group, so the refresh removes one group.
	seedCachedUsageGroups(t, prov.id, "m1", 80.0, 70.0)
	seedCachedUsageGroups(t, prov.id, "m2", 60.0)

	out := runNonTTYUsage(t, UnifiedUsageOptions{ProfilesToLoad: waveProfiles(prov.id, names)})
	for _, name := range names {
		if got := countUsageLines(out, prov.id, name); got != 1 {
			t.Errorf("profile=%s printed %d group row(s) after the refresh, want 1:\n%s", name, got, out)
		}
	}
	if strings.Contains(out, "Gemini Models") {
		t.Errorf("the group removed by the refresh survived the merge:\n%s", out)
	}
}

// TestUsageInitialLiveQueryKeepsSpinnerUntilBatch reproduces the review
// finding: the initial cached load turned the loading spinner off without
// marking the single live query it then dispatched, both with and without
// --refresh.
func TestUsageInitialLiveQueryKeepsSpinnerUntilBatch(t *testing.T) {
	for _, forceLive := range []bool{false, true} {
		name := "without-refresh"
		if forceLive {
			name = "with-refresh"
		}
		t.Run(name, func(t *testing.T) {
			waveSetupEnv(t)
			prov := newWaveProvider("usage-spinner")
			waveRegisterProvider(t, prov)
			names := []string{"s1", "s2"}
			waveSeedProfiles(t, prov.id, names)
			profiles := waveProfiles(prov.id, names)

			m := newUnifiedUsageModel(UnifiedUsageOptions{ProfilesToLoad: profiles, ForceLiveRefresh: forceLive})
			now := m.latestLoadAt
			if now.IsZero() {
				t.Fatal("initial quota load must record its request time on the model")
			}
			loaded := loadQuotasCmdOpts(profiles, nil, false, now)()
			res, nextCmd := m.Update(loaded)
			m = res.(usageTableModel)

			if !m.loadingQuotas && len(m.refreshing) == 0 {
				t.Errorf("forceLive=%v the initial live query dropped the loading spinner before it finished", forceLive)
			}
			if _, tick := m.Update(spinnerTickMsg{}); tick == nil {
				t.Errorf("forceLive=%v the spinner stopped while the live query was still running", forceLive)
			}

			if nextCmd == nil {
				t.Fatal("the initial load must schedule the single live query")
			}
			msg := nextCmd()
			batch, ok := msg.(accountsRefreshedMsg)
			if !ok {
				t.Fatalf("initial live query returned %T want accountsRefreshedMsg", msg)
			}
			if len(batch.results) != len(names) {
				t.Fatalf("batch results=%d want %d", len(batch.results), len(names))
			}
			res, _ = m.Update(batch)
			m = res.(usageTableModel)
			if m.loadingQuotas || len(m.refreshing) > 0 {
				t.Errorf("forceLive=%v the loading spinner did not stop after the live query answered", forceLive)
			}
		})
	}
}

// TestUsageRefreshSummaryUsesAcceptedObservations reproduces the review
// finding: the summary hour came from the producer's observedAt — computed
// before generation/age/manual filtering — and fell back to startedAt when no
// observation existed.
func TestUsageRefreshSummaryUsesAcceptedObservations(t *testing.T) {
	previous := localization.Current()
	localization.Set("en")
	t.Cleanup(func() { localization.Set(previous) })

	t.Run("the newest rejected result does not set the hour", func(t *testing.T) {
		now := time.Now()
		m := newUnifiedUsageModel(UnifiedUsageOptions{
			Rows: []UsageTableRow{
				generationTestRowFor("codex", "work", "acct", "1", "displayed", now.Add(-5*time.Hour)),
			},
			ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "work"}, {Provider: "codex", Name: "other"}},
		})
		msg := accountsRefreshedMsg{
			results: []accountRefreshedMsg{
				{
					provider:    "codex",
					profile:     "work",
					rows:        []UsageTableRow{generationTestRowFor("codex", "work", "acct", "1", "accepted", now.Add(-3*time.Hour))},
					probeResult: "updated",
					requestedAt: now.Add(-2 * time.Hour),
				},
				{
					provider:    "codex",
					profile:     "other",
					rows:        []UsageTableRow{generationTestRowFor("codex", "other", "acct2", "1", "rejected", now.Add(-time.Hour))},
					probeResult: "updated",
					superseded:  true,
					requestedAt: now.Add(-2 * time.Hour),
				},
			},
		}
		res, _ := m.Update(msg)
		m = res.(usageTableModel)
		accepted := now.Add(-3 * time.Hour).Format("15:04")
		if !strings.Contains(m.statusMsg, accepted) {
			t.Errorf("summary %q misses the accepted observation hour %q", m.statusMsg, accepted)
		}
		rejected := now.Add(-time.Hour).Format("15:04")
		if strings.Contains(m.statusMsg, rejected) {
			t.Errorf("summary %q used the hour of a rejected result", m.statusMsg)
		}
	})

	t.Run("an accepted result without measurement invents no hour", func(t *testing.T) {
		now := time.Now()
		m := newUnifiedUsageModel(UnifiedUsageOptions{
			Rows: []UsageTableRow{
				generationTestRowFor("codex", "work", "acct", "1", "displayed", now.Add(-5*time.Hour)),
			},
			ProfilesToLoad: []model.Profile{{Provider: "codex", Name: "work"}},
		})
		unmeasured := generationTestRowFor("codex", "work", "acct", "1", "unmeasured", time.Time{})
		msg := accountsRefreshedMsg{
			results: []accountRefreshedMsg{
				{
					provider:    "codex",
					profile:     "work",
					rows:        []UsageTableRow{unmeasured},
					probeResult: "failed",
					requestedAt: now,
				},
			},
		}
		res, _ := m.Update(msg)
		m = res.(usageTableModel)
		for _, invented := range []string{
			now.Add(-time.Minute).Format("15:04"),
			now.Format("15:04"),
			now.Add(time.Minute).Format("15:04"),
		} {
			if strings.Contains(m.statusMsg, invented) {
				t.Errorf("summary %q invented the observation hour %q without any measurement", m.statusMsg, invented)
			}
		}
		if !strings.Contains(m.statusMsg, "1 failed") {
			t.Errorf("summary %q must still report the accepted outcome counts", m.statusMsg)
		}
	})
}

// TestRefreshAllFinalizesFilteredProfiles reproduces the review finding: R
// marks refreshing/manualReads for every requested profile, but profiles that
// the batch filter drops never receive a completion, so their markers hang.
func TestRefreshAllFinalizesFilteredProfiles(t *testing.T) {
	previous := localization.Current()
	localization.Set("pt-BR")
	t.Cleanup(func() { localization.Set(previous) })
	waveSetupEnv(t)
	prov := newWaveProvider("usage-filtered")
	waveRegisterProvider(t, prov)
	names := []string{"f1", "f2"}
	waveSeedProfiles(t, prov.id, names)
	profiles := waveProfiles(prov.id, names)

	t.Run("a profile filtered out still finishes its own request", func(t *testing.T) {
		m := newUnifiedUsageModel(UnifiedUsageOptions{
			Rows: []UsageTableRow{
				{Provider: prov.id, Profile: "f1", Status: "OK"},
				{Provider: prov.id, Profile: "f2", Status: "OK"},
			},
			ProfilesToLoad: profiles,
		})
		m.loadingQuotas = false
		m = pressUsageKey(t, m, 'R')
		key2 := profileKey(prov.id, "f2")
		if !m.refreshing[key2] || m.manualReads[key2].IsZero() {
			t.Fatal("R must mark every requested profile")
		}
		at := m.latestReadAt[key2]
		// f2 disappears between the request and the collection.
		removeGenerationProfile(t, prov.id, "f2")
		msg := refreshAllCmd(profiles, m.options.Defaults, at)()
		res, _ := m.Update(msg)
		m = res.(usageTableModel)
		if m.refreshing[key2] {
			t.Error("the filtered profile's refresh marker was stranded")
		}
		if !m.manualReads[key2].IsZero() {
			t.Error("the filtered profile's manual read was stranded")
		}
		if got := prov.callsFor("f2"); got != 0 {
			t.Errorf("the removed profile received %d probe(s), want 0", got)
		}
		if !strings.Contains(m.statusMsg, "1 atualizada(s)") {
			t.Errorf("the accepted profile was not counted exactly once: %q", m.statusMsg)
		}
		if strings.Contains(m.statusMsg, "2 atualizada") {
			t.Errorf("the filtered profile was counted as a query: %q", m.statusMsg)
		}
	})

	t.Run("a newer request for the filtered key keeps its markers", func(t *testing.T) {
		m := newUnifiedUsageModel(UnifiedUsageOptions{
			Rows: []UsageTableRow{
				{Provider: prov.id, Profile: "f1", Status: "OK"},
				{Provider: prov.id, Profile: "f2", Status: "OK"},
			},
			ProfilesToLoad: profiles,
		})
		m.loadingQuotas = false
		m = pressUsageKey(t, m, 'R')
		key1, key2 := profileKey(prov.id, "f1"), profileKey(prov.id, "f2")
		later := m.latestReadAt[key2].Add(time.Second)
		m.claimManualRead(key2, later)
		m.refreshing[key2] = true
		m.latestReadAt[key2] = later
		removeGenerationProfile(t, prov.id, "f2")
		msg := refreshAllCmd(profiles, m.options.Defaults, m.latestReadAt[key1])()
		res, _ := m.Update(msg)
		m = res.(usageTableModel)
		if !m.refreshing[key2] || !m.manualReads[key2].Equal(later) {
			t.Error("the older batch cleared the newer request's markers")
		}
		if got := prov.callsFor("f2"); got != 0 {
			t.Errorf("the removed profile received %d probe(s), want 0", got)
		}
	})
}
