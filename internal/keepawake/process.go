//go:build !windows

package keepawake

import (
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// A helper refused by the system ends almost at once; this is how long it gets.
const helperSettle = 200 * time.Millisecond

// hold runs a helper that keeps the request for as long as it lives. Its input
// is a pipe from this process, so it also ends if Nexus is killed.
func hold(cmd *exec.Cmd) (func(), error) {
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		return nil, fmt.Errorf("%s ended at once: %w", cmd.Path, errors.Join(errors.New("request refused"), err))
	case <-time.After(helperSettle):
	}
	return func() {
		_ = input.Close()
		_ = cmd.Process.Kill()
		<-ended
	}, nil
}
