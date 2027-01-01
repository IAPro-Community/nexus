package registry

import (
	"encoding/json"
	"testing"
	"time"
)

func TestForegroundAgentLivesOnTheShellRow(t *testing.T) {
	reg := NewRegistry(t.TempDir() + "/runtimes.json")
	shell := RuntimeSession{RuntimeID: "s", ProviderID: "shell", State: StateRunning, Labels: map[string]string{"nexus.shell_slot": "a"}}
	if err := reg.Register(shell); err != nil {
		t.Fatal(err)
	}
	want := ForegroundAgent{ProviderID: "claude", ProviderSessionID: "abc", StartedAt: time.Unix(1020, 0).UTC(), Login: LoginComputer}
	if err := reg.SetForegroundAgent("s", &want); err != nil {
		t.Fatal(err)
	}
	got, _ := reg.Get("s")
	if agent, ok := got.Foreground(); !ok || agent != want || got.AgentProvider() != "claude" {
		t.Fatalf("agent=%+v ok=%v provider=%s", agent, ok, got.AgentProvider())
	}

	// A terminal opened by an earlier Nexus rewrites the whole file and drops
	// the fields it does not know. Labels are the part it keeps.
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var older struct {
		Labels map[string]string `json:"labels"`
	}
	if err := json.Unmarshal(raw, &older); err != nil {
		t.Fatal(err)
	}
	if agent, ok := (RuntimeSession{ProviderID: "shell", State: StateRunning, Labels: older.Labels}).Foreground(); !ok || agent != want {
		t.Fatalf("an older writer lost the agent: %+v", agent)
	}

	ended := got
	ended.State = StateStopped
	if _, ok := ended.Foreground(); ok {
		t.Fatal("a closed terminal still shows an agent")
	}
	if err := reg.SetForegroundAgent("s", nil); err != nil {
		t.Fatal(err)
	}
	got, _ = reg.Get("s")
	if _, ok := got.Foreground(); ok || got.AgentProvider() != "shell" || got.Labels["nexus.shell_slot"] != "a" {
		t.Fatalf("not cleared: %+v", got.Labels)
	}
}

func TestForegroundAgentIgnoresDamagedLabels(t *testing.T) {
	for _, label := range []string{"", "{", `{"provider_id":""}`} {
		s := RuntimeSession{ProviderID: "shell", State: StateRunning, Labels: map[string]string{LabelForegroundAgent: label}}
		if _, ok := s.Foreground(); ok || s.AgentProvider() != "shell" {
			t.Fatalf("label %q was accepted", label)
		}
	}
}
