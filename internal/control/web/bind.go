package web

import (
	"fmt"
	"net"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
)

// cgnatRange is the CGNAT shared-address range 100.64.0.0/10 (RFC 6598).
// net.IP.IsPrivate() does NOT cover it, so it is handled explicitly.
var cgnatRange = net.IPNet{
	IP:   net.ParseIP("100.64.0.0"),
	Mask: net.CIDRMask(10, 32),
}

// ValidateManagerLAN requires an explicit private-network allowlist and also
// verifies that the listener itself belongs to one of those networks. The
// no-password manager mode must never bind a public or wildcard address.
func ValidateManagerLAN(host string, cidrValues []string) ([]*net.IPNet, error) {
	bindIP := net.ParseIP(strings.TrimSpace(host))
	if bindIP == nil || bindIP.IsUnspecified() || bindIP.IsMulticast() {
		return nil, fmt.Errorf("manager internal mode requires an explicit unicast IP address")
	}
	if !isManagerLANIP(bindIP) {
		return nil, fmt.Errorf("manager internal mode can only bind to a private, loopback, or link-local address")
	}
	if len(cidrValues) == 0 {
		return nil, fmt.Errorf("manager internal mode requires at least one --manager-allow-cidr private network")
	}

	networks := make([]*net.IPNet, 0, len(cidrValues))
	bindAllowed := false
	for _, value := range cidrValues {
		_, network, err := net.ParseCIDR(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("invalid manager allow CIDR %q: %w", value, err)
		}
		first := network.IP
		last := lastIP(network)
		if !isManagerLANIP(first) || !isManagerLANIP(last) {
			return nil, fmt.Errorf("manager allow CIDR %q must stay entirely within a private, loopback, or link-local range", value)
		}
		networks = append(networks, network)
		if network.Contains(bindIP) {
			bindAllowed = true
		}
	}
	if !bindAllowed {
		return nil, fmt.Errorf("manager listener %s is outside the configured manager allow CIDRs", bindIP)
	}
	return networks, nil
}

func isManagerLANIP(ip net.IP) bool {
	return ip != nil && !ip.IsUnspecified() && !ip.IsMulticast() && (ip.IsLoopback() || isPrivateIP(ip))
}

func lastIP(network *net.IPNet) net.IP {
	last := append(net.IP(nil), network.IP.Mask(network.Mask)...)
	for index := range last {
		last[index] |= ^network.Mask[index]
	}
	return last
}

// ValidateBind enforces the loopback-default binding policy.
//
//   - loopback addresses: always allowed
//   - nexus.localhost: always allowed (RFC 6761 loopback hostname)
//   - unspecified addresses (0.0.0.0, ::): always refused (A8 security requirement)
//   - private / CGNAT / link-local addresses: allowed only with an explicit
//     --remote opt-in (strong auth + Origin policy remain enforced)
//   - public addresses: always refused — no TLS/identity solution exists yet
func ValidateBind(host string, remote bool) error {
	if host == "" || host == "localhost" {
		host = "127.0.0.1"
	}
	if host == nexusHostname {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("refusing to bind to host %q: only IP addresses are accepted for --listen", host)
	}
	if ip.IsLoopback() {
		return nil
	}
	if ip.IsUnspecified() {
		return fmt.Errorf("refusing to bind to wildcard address %s: specify an explicit loopback (127.0.0.1) or private/VPN interface IP with --remote", host)
	}
	if isPrivateIP(ip) {
		if remote {
			return nil
		}
		return fmt.Errorf("refusing to bind to private address %s: pass --remote to explicitly allow non-loopback binding; prefer SSH port forwarding (ssh -N -L local:127.0.0.1:port user@machine) or a private VPN", host)
	}
	return fmt.Errorf("refusing to bind to public address %s: the Web Control Center must not be exposed on a public interface without an explicit TLS/identity solution; use an SSH tunnel or a private VPN instead", host)
}

// hostFilesystemEnabled keeps host-wide filesystem actions local to the
// machine running Nexus. Remote mode remains available for agent operations,
// but must not become a remote file browser or arbitrary directory creator.
// remoteExposureActive reports whether this process is reachable beyond the
// machine: an active Quick Tunnel or a configured remote origin. Local bind is
// not enough to treat the API as local.
func remoteOriginConfigured() bool {
	origin, _ := originpolicy.RemoteOrigin()
	return origin != ""
}

func hostFilesystemEnabled(host string) bool {
	if host == "" || host == "localhost" || host == nexusHostname {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isPrivateIP reports whether ip is RFC1918, ULA, link-local, or CGNAT.
func isPrivateIP(ip net.IP) bool {
	if ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	return cgnatRange.Contains(ip)
}
