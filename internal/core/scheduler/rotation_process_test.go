package scheduler

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func TestBalancedDistributionAcrossProcesses(t *testing.T) {
	if os.Getenv("NEXUS_ROTATION_PROCESS_HELPER") == "1" {
		gate := os.Getenv("NEXUS_ROTATION_PROCESS_GATE")
		if err := os.WriteFile(os.Getenv("NEXUS_ROTATION_PROCESS_READY"), []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(30 * time.Second)
		for {
			if _, err := os.Stat(gate); err == nil {
				break
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if time.Now().After(deadline) {
				t.Fatal("start gate timed out")
			}
			time.Sleep(5 * time.Millisecond)
		}
		selector := NewSelector(config.NewDefaultConfig(), quota.NewEngine(5*time.Minute), cooldown.NewTracker())
		profiles := []model.Profile{}
		accounts := map[string]model.AccountInfo{}
		for _, name := range []string{"a", "b", "c"} {
			profile, account := aliasProfileAccount(name, "synthetic-"+name, 80, time.Now())
			profiles, accounts[name] = append(profiles, profile), account
		}
		result, err := selector.SelectNextBalancedProfile(context.Background(), "agy", os.Getenv("NEXUS_ROTATION_WORKSPACE"), profiles, accounts, nil)
		if err != nil || result == nil || result.SelectedProfile == nil {
			t.Fatalf("selection failed: %v", err)
		}
		fmt.Printf("PICK=%s\n", result.SelectedProfile.Name)
		return
	}
	root := t.TempDir()
	t.Setenv("AI_CLI_DATA_DIR", filepath.Join(root, "data"))
	t.Setenv("AI_CLI_CONFIG_DIR", filepath.Join(root, "config"))
	t.Setenv("AI_CLI_STATE_DIR", filepath.Join(root, "state"))
	t.Setenv("NEXUS_ROTATION_WORKSPACE", filepath.Join(root, "workspace"))
	for round := 1; round <= 2; round++ {
		gate := filepath.Join(root, fmt.Sprintf("gate-%d", round))
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		const launches = 30
		outputs := make([]string, launches)
		errs := make([]error, launches)
		var wg sync.WaitGroup
		for i := 0; i < launches; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestBalancedDistributionAcrossProcesses$", "-test.timeout=45s")
				ready := filepath.Join(root, fmt.Sprintf("ready-%d-%d", round, i))
				cmd.Env = append(os.Environ(), "NEXUS_ROTATION_PROCESS_HELPER=1", "NEXUS_ROTATION_PROCESS_GATE="+gate, "NEXUS_ROTATION_PROCESS_READY="+ready)
				out, err := cmd.CombinedOutput()
				outputs[i], errs[i] = string(out), err
			}(i)
		}
		deadline := time.Now().Add(30 * time.Second)
		for {
			ready := 0
			for i := 0; i < launches; i++ {
				if _, err := os.Stat(filepath.Join(root, fmt.Sprintf("ready-%d-%d", round, i))); err == nil {
					ready++
				} else if !os.IsNotExist(err) {
					t.Fatal(err)
				}
			}
			if ready == launches {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("only %d/%d processes reached the start barrier", ready, launches)
			}
			time.Sleep(5 * time.Millisecond)
		}
		if err := os.WriteFile(gate, []byte("start"), 0600); err != nil {
			t.Fatal(err)
		}
		wg.Wait()
		cancel()
		counts := map[string]int{}
		for i, out := range outputs {
			if errs[i] != nil {
				t.Fatalf("child %d: %v: %s", i, errs[i], out)
			}
			for _, line := range strings.Split(out, "\n") {
				if strings.HasPrefix(line, "PICK=") {
					counts[strings.TrimPrefix(line, "PICK=")]++
				}
			}
		}
		t.Logf("round %d across 30 processes: %v", round, counts)
		if len(counts) != 3 || counts["a"] != 10 || counts["b"] != 10 || counts["c"] != 10 {
			t.Fatalf("distribution not fair: %v", counts)
		}
	}
}
