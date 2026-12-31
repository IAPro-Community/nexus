package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestNexStrollRunnerWalksAndStopsAsking(t *testing.T) {
	moves := 0
	ctrl := desktop.NewNexV2Controller(
		desktop.NewNexV2StateManager(filepath.Join(t.TempDir(), "state.json")),
		desktop.NexV2PlatformCapabilities{GlobalPositioning: true, Platform: "linux", Session: "x11"},
		desktop.NexV2WindowHooks{
			ApplyRect: func(application.Rect) { moves++ },
			GetDisplays: func() []desktop.DisplayDescriptor {
				return []desktop.DisplayDescriptor{{ID: "DP-1", WorkArea: application.Rect{Width: 1920, Height: 1080}, ScaleFactor: 1, Primary: true}}
			},
		})
	if _, err := ctrl.SetQuietHours("00:00", "00:00"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	directions := make(chan int, 16)
	runner := newNexStrollRunner(ctrl, func() bool { return true }, func(d int) { directions <- d })
	first := true
	runner.pause = func() time.Duration {
		if first {
			first = false
			return time.Millisecond
		}
		return time.Hour
	}
	runner.random = func() float64 { return 0.5 }
	done := make(chan struct{})
	go func() { runner.Run(ctx); close(done) }()
	select {
	case d := <-directions:
		if d != -1 {
			t.Fatalf("from the right corner Nex walks left, got %d", d)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Nex never left")
	}
	// Turning it off in the middle brings Nex home at once.
	if _, err := ctrl.SetStroll(false); err != nil {
		t.Fatal(err)
	}
	select {
	case d := <-directions:
		if d != 0 {
			t.Fatalf("direction=%d after turning strolls off", d)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Nex kept walking")
	}
	cancel()
	<-done
	if moves == 0 {
		t.Fatal("the window never moved")
	}
}
