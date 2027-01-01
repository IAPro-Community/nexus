package launcher

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestOutputWatcherFollowsTheFileAndStops(t *testing.T) {
	old := outputWatchEvery
	outputWatchEvery = 5 * time.Millisecond
	t.Cleanup(func() { outputWatchEvery = old })
	path := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(path, []byte("lendo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var seen []string
	stop := watchOutput(WithOutputWatcher(context.Background(), func(output string) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, output)
	}), path)
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		count := len(seen)
		mu.Unlock()
		if count > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	if err := os.WriteFile(path, []byte("lendo\ndepois\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	if len(seen) != 1 || seen[0] != "lendo\n" {
		t.Fatalf("seen = %q", seen)
	}
	watchOutput(context.Background(), path)()
}
