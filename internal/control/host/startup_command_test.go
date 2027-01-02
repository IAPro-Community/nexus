package host

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// The first-run guide opens a plain project terminal, without a workspace slot,
// and relies on it typing the installer or the sign-in.
func TestStartupCommandRunsInAnyNewShell(t *testing.T) {
	run := map[string]string{registry.LabelRunStartupCommand: "1", registry.LabelStartupCommand: " echo hi "}
	cases := []struct {
		provider string
		labels   map[string]string
		want     string
	}{
		{"shell", run, "echo hi"},
		{"shell", map[string]string{registry.LabelStartupCommand: "echo hi"}, ""},
		{"claude", run, ""},
		{"shell", nil, ""},
	}
	for _, c := range cases {
		sh := &SessionHost{session: registry.RuntimeSession{ProviderID: c.provider, Labels: c.labels}}
		if got := sh.startupCommand(); got != c.want {
			t.Errorf("%s %v: got %q, want %q", c.provider, c.labels, got, c.want)
		}
	}
}
