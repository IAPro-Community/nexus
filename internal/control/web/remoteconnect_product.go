package web

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/control/workspace"
)

// remoteWorkspaceList is the first typed product operation for the SDK
// transport. It uses the same workspace store and response DTO as the
// existing GET /api/v1/workspaces, without forwarding HTTP or minting a
// legacy bearer/session cookie. The SDK session gate must authorize the
// grant before calling this adapter. No other operations are implicit.
func remoteWorkspaceList(ctx context.Context, grant remoteconnect.DeviceGrant, payload json.RawMessage, list func() []workspace.Project) (json.RawMessage, error) {
	if ctx == nil || ctx.Err() != nil || list == nil ||
		(grant.Scope != RoleViewer && grant.Scope != RoleController) ||
		grant.RevokedAt != 0 || string(payload) != "null" {
		return nil, errors.New("remote workspace operation denied")
	}
	return json.Marshal(list())
}
