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

func TestNexResearchAllowsOnlyAllocatedGlobalIPv6Prefixes(t *testing.T) {
	for _, raw := range []string{
		"4000::1",
		"8000::1",
		"c000::1",
		"fe00::1",
		"fe40::1",
		"2b00::1",
		"2d00::1",
		"2e00::1",
		"3000::1",
		"3800::1",
		"3c00::1",
		"3e00::1",
		"3f00::1",
		"3f80::1",
		"3fc0::1",
		"3fe0::1",
		"3ff0::1",
		"3ff8::1",
		"3ffc::1",
		"3ffe::1",
		"3fff::1",
		"5f01::1",
		"::ffff:0:192.168.0.1",
	} {
		if publicResearchAddr(netip.MustParseAddr(raw)) {
			t.Errorf("publicResearchAddr(%q) = true, want false", raw)
		}
	}

	for _, raw := range []string{
		"2001:4860:4860::8888",
		"2606:4700:4700::1111",
		"2a00:1450:4001::1",
	} {
		if !publicResearchAddr(netip.MustParseAddr(raw)) {
			t.Errorf("publicResearchAddr(%q) = false, want true", raw)
		}
	}
}
