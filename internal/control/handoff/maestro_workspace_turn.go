package handoff

import (
	"context"
	"errors"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
)

func maestroWorkspaceTurnMethod(init maestroBridgeInit) (string, error) {
	if init.ProtocolVersion != maestroBridgeProtocolVersion || !init.Capabilities.WorkspaceTurnPrepare {
		return "", errors.New("external Maestro does not support workspace.turn.prepare")
	}
	return "workspace.turn.prepare", nil
}

// FetchMaestroWorkspaceTurn negotiates the existing project-scoped Bridge.
// This is a read-only preflight, not dispatch authorization. The caller owns
// workspace resolution, user authorization, and later provider admission.
func FetchMaestroWorkspaceTurn(ctx context.Context, request maestro.TurnRequest) (maestro.PreparedTurn, error) {
	request.Provider = maestro.CanonicalProvider(request.Provider)
	if err := request.Validate(); err != nil {
		return maestro.PreparedTurn{}, err
	}
	params := map[string]any{
		"schemaVersion": request.SchemaVersion,
		"turnId":        request.TurnID,
		"sessionId":     request.SessionID,
		"provider":      request.Provider,
		"cwd":           request.CWD,
		"prompt":        request.Prompt,
	}
	raw, method, err := maestroBridgeCall(ctx, request.CWD, 15*time.Second, maestroWorkspaceTurnMethod, params)
	if err != nil {
		return maestro.PreparedTurn{}, err
	}
	if method != "workspace.turn.prepare" {
		return maestro.PreparedTurn{}, errors.New("unexpected Maestro workspace turn method")
	}
	return maestro.DecodePrepared(raw, request)
}
