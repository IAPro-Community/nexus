package browsercontrol

import (
	"net/netip"
	"testing"
)

func TestNexResearchDummyIPv6PrefixIsNotPublic(t *testing.T) {
	for _, raw := range []string{
		"100:0:0:1::1",
		"100:0:0:1:ffff:ffff:ffff:ffff",
	} {
		if publicResearchAddr(netip.MustParseAddr(raw)) {
			t.Errorf("publicResearchAddr(%q) = true, want false", raw)
		}
	}
}

func TestNexResearchSiteLocalIPv6PrefixIsNotPublic(t *testing.T) {
	for _, raw := range []string{
		"fec0::1",
		"feff:ffff:ffff:ffff:ffff:ffff:ffff:ffff",
	} {
		if publicResearchAddr(netip.MustParseAddr(raw)) {
			t.Errorf("publicResearchAddr(%q) = true, want false", raw)
		}
	}
}
