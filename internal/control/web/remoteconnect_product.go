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

// RemoteConnectServices is what the product lends to those operations.
type RemoteConnectServices struct {
	Open RemoteConnectSessionOpener
	Push RemoteConnectPush
}

// RemoteConnectOperations returns the typed product operations exposed to the
// SDK Remote Connect transport: the read-only workspace listing, the exchange
// that opens the Nexus web interface for the admitted device and that device's
// own notifications. No
// other operation is implicit. The product keeps ownership of the workspace
// store, the web sessions and the role labels.
func RemoteConnectOperations(projects *workspace.Store, services RemoteConnectServices) ([]remoteconnect.Operation, error) {
	if projects == nil {
		return nil, errors.New("remote workspace store unavailable")
	}
	if services.Open == nil || services.Push == nil {
		return nil, errors.New("remote web services unavailable")
	}
	return append([]remoteconnect.Operation{{
		Name:   "workspace.list",
		Scopes: []string{RoleViewer, RoleController},
		Handle: func(ctx context.Context, grant remoteconnect.DeviceGrant, payload json.RawMessage) (json.RawMessage, error) {
			return remoteWorkspaceList(ctx, grant, payload, projects.List)
		},
	}, {
		Name:   remoteConnectSessionOperation,
		Scopes: []string{RoleViewer, RoleController},
		Handle: func(ctx context.Context, grant remoteconnect.DeviceGrant, payload json.RawMessage) (json.RawMessage, error) {
			return remoteSessionOpen(ctx, grant, payload, services.Open)
		},
	}}, remoteConnectPushOperations(services.Push)...), nil
}
