package runtime

import (
	sdkruntime "github.com/IAPro-Community/IAPro-SDK/runtime"
)

// ResolvedCommand describes the artifact selected for a provider and the
// launcher required to execute it on the current operating system. The
// resolution rules (PATHEXT order, npm `.cmd` shim detection, Windows
// launcher selection) are owned by the SDK.
type ResolvedCommand = sdkruntime.ResolvedCommand

const (
	CommandExecutable = sdkruntime.CommandExecutable
	CommandCmd        = sdkruntime.CommandCmd
	CommandBatch      = sdkruntime.CommandBatch
	CommandPowerShell = sdkruntime.CommandPowerShell
)

// LookPath searches for an executable in the system PATH and standard developer
// directories (e.g. ~/.local/bin, ~/.bun/bin, ~/.opencode/bin, ~/.cargo/bin,
// ~/.nvm/versions/node/*/bin). Resolution is shared with the SDK.
func LookPath(name string) (string, error) {
	return sdkruntime.LookPath(name)
}

// ResolveCommand finds a provider artifact and describes how it must be
// launched. The shared implementation prefers PATHEXT candidates over an
// extensionless npm shim and resolves npm `.cmd` shims to their real target so
// provider prompts stay argv data instead of being reparsed by cmd.exe.
func ResolveCommand(name string) (ResolvedCommand, error) {
	return sdkruntime.ResolveCommand(name)
}
