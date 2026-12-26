package nexus

import (
	"fmt"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

// hostSandboxReviewGuarantee is the review boundary Nexus enforces itself for
// providers without a native read-only sandbox: the workspace is mounted
// read-only, the host filesystem is read-only, the profile home stays writable
// and network egress is locked to the forwarded loopback gateway. It is
// strictly weaker than a provider-native READ_ONLY_NO_NETWORK guarantee, and
// consumers must treat it as such (review turns keep the OS read-only mount).
const hostSandboxReviewGuarantee = "HOST_SANDBOX_READ_ONLY_NO_NETWORK"

var reviewIsolationSatisfies = map[string]bool{
	"READ_ONLY_NO_NETWORK":     true,
	hostSandboxReviewGuarantee: true,
}

// effectiveReviewIsolation applies the host sandbox promotion to the review
// guarantee. A provider without a native read-only mode gets the host-sandbox
// guarantee when the OS boundary is available and verified for it.
func effectiveReviewIsolation(provider string, verify isolationVerifier) (string, string) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if !providerSandboxCapable(provider) {
		return "", ""
	}
	if verify == nil {
		return "", ""
	}
	verified, mechanism := verify(provider)
	if !verified {
		return "", ""
	}
	message := "host OS sandbox read-only/no-network"
	if strings.TrimSpace(mechanism) != "" {
		message += " (" + strings.TrimSpace(mechanism) + ")"
	}
	return hostSandboxReviewGuarantee, message
}

// reviewIsolationLevel resolves the review guarantee used by admission: the
// provider's own read-only level when it has one, otherwise the host sandbox
// guarantee.
func reviewIsolationLevel(provider string, verify isolationVerifier) (string, string, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if _, ok := spec.Get(provider); !ok {
		return "", "", fmt.Errorf("provider contract is unknown")
	}
	// nativeProviderIsolation reports its level even when UNVERIFIED; only
	// the boolean distinguishes a real READ_ONLY_NO_NETWORK guarantee.
	level, native := nativeProviderIsolation(provider, true)
	if native {
		return string(level), "", nil
	}
	guarantee, message := effectiveReviewIsolation(provider, verify)
	if guarantee == "" {
		return "", "", fmt.Errorf("read-only/no-network isolation is not verified for this provider")
	}
	return guarantee, message, nil
}
