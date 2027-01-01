package launcher

import (
	"context"
	"io"
	"os"
	"time"
)

type outputWatcherKey struct{}

// outputWatchEvery is a variable so tests need not wait.
var outputWatchEvery = 700 * time.Millisecond

// outputWatchLimit bounds what is read of a long turn on each look.
const outputWatchLimit = 256 << 10

// WithOutputWatcher asks a contained run to report what the provider has
// printed while it is still running. The calls stop before the run returns.
func WithOutputWatcher(ctx context.Context, watch func(output string)) context.Context {
	return context.WithValue(ctx, outputWatcherKey{}, watch)
}

// watchOutput follows the output file; the returned function stops it.
func watchOutput(ctx context.Context, path string) (stop func()) {
	watch, _ := ctx.Value(outputWatcherKey{}).(func(string))
	if watch == nil {
		return func() {}
	}
	done, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		ticker := time.NewTicker(outputWatchEvery)
		defer ticker.Stop()
		seen := int64(0)
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
			}
			file, err := os.Open(path)
			if err != nil {
				continue
			}
			info, err := file.Stat()
			if err == nil && info.Size() != seen {
				seen = info.Size()
				if _, err = file.Seek(max(0, seen-outputWatchLimit), io.SeekStart); err == nil {
					if data, err := io.ReadAll(io.LimitReader(file, outputWatchLimit)); err == nil {
						watch(string(data))
					}
				}
			}
			_ = file.Close()
		}
	}()
	return func() { close(done); <-finished }
}
