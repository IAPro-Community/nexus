//go:build linux

package fallback

import (
	"os"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/containment"
)

func TestMain(m *testing.M) {
	if ok, args := containment.IsSupervisorInvocation(os.Args[1:]); ok {
		os.Exit(containment.RunSupervisor(args))
	}
	os.Exit(m.Run())
}
