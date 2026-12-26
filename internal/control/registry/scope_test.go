package registry

import "testing"

func TestIsProviderScopedOnlyForUnboundProviderSessions(t *testing.T) {
	cases := []struct {
		name string
		s    RuntimeSession
		want bool
	}{
		{"provider plumbing", RuntimeSession{Labels: map[string]string{LabelScope: ScopeProvider}}, true},
		{"provider label but bound to project", RuntimeSession{Labels: map[string]string{LabelScope: ScopeProvider}, ProjectID: "p1"}, false},
		{"provider label but bound to agent", RuntimeSession{Labels: map[string]string{LabelScope: ScopeProvider}, AgentID: "a1"}, false},
		{"project scope", RuntimeSession{Labels: map[string]string{LabelScope: ScopeProject}}, false},
		{"legacy without label stays visible", RuntimeSession{}, false},
	}
	for _, tc := range cases {
		if got := tc.s.IsProviderScoped(); got != tc.want {
			t.Errorf("%s: IsProviderScoped() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
