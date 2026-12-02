package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// accountsCmd groups every account-related command under one noun. Each verb
// delegates to the historical top-level command, which keeps working as an alias.
func accountsCmd(args []string) error {
	if len(args) == 0 {
		return usageCmd(nil)
	}
	verb, rest := args[0], args[1:]
	switch verb {
	case "list", "usage", "quota":
		return usageCmd(rest)
	case "status":
		return statusCmd(rest)
	case "profiles":
		return profilesCmd(rest)
	case "providers":
		return providersCmd(rest)
	case "add":
		return addCmd(rest)
	case "import":
		return importCmd()
	case "remove", "rm":
		return removeCmd(rest)
	case "rename":
		return renameCmd(rest)
	case "login":
		return loginCmd(rest)
	case "logout":
		return logoutCmd(rest)
	case "use", "switch":
		return useCmd(rest)
	case "inspect":
		return inspectCmd(rest)
	case "explain":
		return explainCmd(rest)
	case "bind":
		return bindCmd(rest)
	case "unbind":
		return unbindCmd(rest)
	case "bindings":
		return bindingsCmd(rest)
	case "current":
		return currentCmd(rest)
	}
	if strings.HasPrefix(verb, "-") {
		return usageCmd(args)
	}
	return errors.New(localization.T("accounts.unknown_verb", map[string]any{"Verb": verb, "Prog": progName()}))
}

// runtimeCmd groups supervised runtime commands under one noun.
func runtimeCmd(args []string) error {
	if len(args) == 0 {
		return controlRunningCmd(nil)
	}
	verb, rest := args[0], args[1:]
	switch verb {
	case "ps", "list", "running":
		return controlRunningCmd(rest)
	case "start":
		return controlStartCmd(rest)
	case "stop":
		return controlStopCmd(rest)
	case "attach":
		return controlAttachCmd(rest)
	case "handoff":
		return controlHandoffCmd(rest)
	case "continue":
		return controlContinueCmd(rest)
	case "ui", "control":
		return controlCmd(rest)
	}
	return errors.New(localization.T("runtime.unknown_verb", map[string]any{"Verb": verb, "Prog": progName()}))
}

// usage prints the short, grouped help. `help all` prints every command.
func usage() {
	fmt.Println(localization.T("help.header", map[string]any{"Version": buildinfo.Version}))
	fmt.Println(localization.T("help.usage"))
	fmt.Println(localization.T("help.short", map[string]any{"P": progName()}))
	fmt.Println(localization.T("help.language"))
}
