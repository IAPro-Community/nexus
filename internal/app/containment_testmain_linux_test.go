//go:build linux

package app

import (
	"os"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/containment"
)

// TestMain lets app.test serve as the same-binary containment supervisor when
// application tests exercise direct provider execution. Without this dispatch,
// the child re-enters the test suite and recursively launches more supervisors.
func TestMain(m *testing.M) {
	if ok, args := containment.IsSupervisorInvocation(os.Args[1:]); ok {
		os.Exit(containment.RunSupervisor(args))
	}
	os.Exit(m.Run())
}
