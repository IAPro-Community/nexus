package spec

import (
	sdkprovider "github.com/IAPro-Community/IAPro-SDK/providers/spec"
)

type CanonicalAlias = sdkprovider.CanonicalAlias

var BuiltinAliases = sdkprovider.BuiltinAliases

// Normalize maps recognized aliases to provider-native flags.
func Normalize(provider string, args []string, userAliases map[string]map[string][]string) []string {
	return sdkprovider.Normalize(provider, args, userAliases)
}

// NormalizePreservingRepeatedArgs maps aliases while retaining repeated
// provider-native arguments such as --add-dir. Alias expansions remain
// deduplicated against each other and already-emitted native equivalents.
func NormalizePreservingRepeatedArgs(provider string, args []string, userAliases map[string]map[string][]string) []string {
	return sdkprovider.NormalizePreservingRepeatedArgs(provider, args, userAliases)
}
