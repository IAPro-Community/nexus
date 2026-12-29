package web

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestNexLocalCompoundQuestion(t *testing.T) {
	for _, prompt := range []string{
		"O que aconteceu desde ontem, quais agentes precisam de mim e como posso continuar de onde parei?",
		"O que mudou desde ontem e onde parei?",
		"What happened since yesterday, which agents need me and how can I pick up where I left off?",
		"Qué pasó desde ayer, qué agentes me necesitan y cómo puedo continuar donde me quedé?",
	} {
		kind, window, ok := parseNexLocalQuestion(prompt, "UTC", time.Now())
		if !ok || kind != "resume" || window == nil || window.Label != "since_yesterday" {
			t.Errorf("unrecognized: %q", prompt)
		}
	}
	if _, _, ok := parseNexLocalQuestion("apague tudo e onde parei", "UTC", time.Now()); ok {
		t.Fatal("unexpected command accepted")
	}
}

func BenchmarkNexAgentSnapshot(b *testing.B) {
	for _, size := range []int{0, 1, 27, 200} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			state := nexus.HUDState{}
			for i := 0; i < size; i++ {
				state.Agents = append(state.Agents, nexus.HUDAgent{ID: fmt.Sprint(i), Status: "RUNNING"})
			}
			b.ReportAllocs()
			for b.Loop() {
				result := formatNexAgentsQuery(state, "pt-BR")
				if len(result.Evidence) != min(size, 5) {
					b.Fatal("incorrect evidence size")
				}
			}
		})
	}
}

func TestNexAgentSamplePreservesTotal(t *testing.T) {
	state := nexus.HUDState{Agents: []nexus.HUDAgent{{ID: "idle", Status: "IDLE"}}}
	for i := range 200 {
		state.Agents = append(state.Agents, nexus.HUDAgent{ID: fmt.Sprint(i), Status: "WORKING"})
	}
	result := formatNexAgentsQuery(state, "en")
	if len(result.Evidence) != 5 || result.Evidence[4].ID != "4" || !strings.Contains(result.Answer, "200 active") || !strings.Contains(result.Answer, "195 more") {
		t.Fatal(result.Answer)
	}
}
