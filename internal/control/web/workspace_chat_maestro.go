package web

import (
	"context"
	"errors"
	"os"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	chatMaestroOff = "the experimental Maestro step is turned off on this server"
	// chatMaestroRefusal starts every message about a turn that was not sent.
	chatMaestroRefusal = "Maestro did not prepare this message: "
)

func chatMaestroEnabled() bool { return os.Getenv("NEXUS_EXPERIMENTAL_HARNESSES") == "1" }

func chatMaestroProblem() error {
	if !chatMaestroEnabled() {
		return errors.New(chatMaestroOff)
	}
	return handoff.MaestroTurnRouteAvailable()
}

// chatMaestroState tells the chat whether to offer the step: nothing while the
// experiment is off, "ready" or "unavailable" otherwise.
func chatMaestroState() string {
	if !chatMaestroEnabled() {
		return ""
	}
	if handoff.MaestroTurnRouteAvailable() != nil {
		return "unavailable"
	}
	return "ready"
}

type chatResolvedView struct {
	*nexus.SingleTurnResolvedResource
	Maestro string `json:"maestro,omitempty"`
	// Models are names worth offering for this account; others can be typed.
	Models []string `json:"models,omitempty"`
}

func chatMaestroRoute(ctx context.Context, st *store.Store, sessionID, message string) (handoff.MaestroTurnRoute, error) {
	project, err := st.GetProject(workspaceChatProjectID(st, sessionID))
	if err != nil {
		return handoff.MaestroTurnRoute{}, errors.New("the project was not found")
	}
	return handoff.FetchMaestroTurnRoute(ctx, project.CanonicalPath, message)
}
