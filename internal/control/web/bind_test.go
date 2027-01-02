package web

import "testing"

func TestValidateBindLoopback(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "::1", "", "localhost"} {
		if err := ValidateBind(host, false); err != nil {
			t.Errorf("loopback host %q should be allowed without --remote, got: %v", host, err)
		}
	}
}

func TestValidateBindPrivateRequiresRemote(t *testing.T) {
	cases := []string{
		"192.168.1.10",
		"10.0.0.5",
		"172.16.0.3",
		"100.64.0.7",    // CGNAT
		"100.127.255.1", // CGNAT upper bound
		"fc00::1",       // ULA
		"169.254.10.1",  // link-local
	}
	for _, host := range cases {
		if err := ValidateBind(host, false); err == nil {
			t.Errorf("private host %q must be refused without --remote", host)
		}
		if err := ValidateBind(host, true); err != nil {
			t.Errorf("private host %q with --remote should be allowed, got: %v", host, err)
		}
	}
}

func TestValidateBindUnspecifiedAlwaysRefused(t *testing.T) {
	for _, host := range []string{"0.0.0.0", "::"} {
		if err := ValidateBind(host, false); err == nil {
			t.Errorf("unspecified wildcard host %q must be refused without --remote", host)
		}
		if err := ValidateBind(host, true); err == nil {
			t.Errorf("unspecified wildcard host %q must be refused even with --remote", host)
		}
	}
}

func TestValidateBindPublicAlwaysRefused(t *testing.T) {
	for _, host := range []string{"8.8.8.8", "1.1.1.1", "200.150.10.5", "2606:4700::1111"} {
		if err := ValidateBind(host, false); err == nil {
			t.Errorf("public host %q must be refused without --remote", host)
		}
		if err := ValidateBind(host, true); err == nil {
			t.Errorf("public host %q must be refused even with --remote", host)
		}
	}
}

func TestValidateBindHostnameRefused(t *testing.T) {
	if err := ValidateBind("example.com", true); err == nil {
		t.Error("hostname must be refused")
	}
}

func TestValidateManagerLANRequiresPrivateExplicitCIDRs(t *testing.T) {
	if _, err := ValidateManagerLAN("127.0.0.1", []string{"127.0.0.0/8"}); err != nil {
		t.Fatalf("loopback manager network should be allowed: %v", err)
	}
	if _, err := ValidateManagerLAN("127.0.0.1", nil); err == nil {
		t.Fatal("manager internal mode must require an explicit CIDR")
	}
	for _, cidr := range []string{"0.0.0.0/0", "8.8.8.0/24", "10.0.0.0/7", "192.168.1.0/24,not-a-cidr"} {
		if _, err := ValidateManagerLAN("127.0.0.1", []string{cidr}); err == nil {
			t.Errorf("unsafe or invalid CIDR %q should be rejected", cidr)
		}
	}
	if _, err := ValidateManagerLAN("127.0.0.1", []string{"192.168.1.0/24"}); err == nil {
		t.Fatal("listener outside the configured allowlist should be rejected")
	}
}

func TestHostFilesystemIsDisabledForRemoteBinds(t *testing.T) {
	if !hostFilesystemEnabled("127.0.0.1") {
		t.Fatal("loopback bind should allow host filesystem operations")
	}
	for _, host := range []string{"10.0.0.5", "192.168.1.10", "fc00::1"} {
		if hostFilesystemEnabled(host) {
			t.Errorf("remote bind %q must not expose host filesystem operations", host)
		}
	}
}
