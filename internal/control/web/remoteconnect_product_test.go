package web

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/control/workspace"
)

func TestRemoteWorkspaceListProductContract(t *testing.T) {
	calls := 0
	projects := []workspace.Project{{ID: "workspace-id", Name: "Example"}}
	list := func() []workspace.Project {
		calls++
		return projects
	}
	want, err := json.Marshal(projects)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{RoleViewer, RoleController} {
		got, err := remoteWorkspaceList(context.Background(), remoteconnect.DeviceGrant{Scope: role}, json.RawMessage("null"), list)
		if err != nil || string(got) != string(want) {
			t.Fatalf("workspace contract mismatch for %s: %v", role, err)
		}
	}
	for _, tc := range []struct {
		grant   remoteconnect.DeviceGrant
		payload string
	}{
		{remoteconnect.DeviceGrant{Scope: "admin"}, "null"},
		{remoteconnect.DeviceGrant{Scope: RoleController, RevokedAt: 1}, "null"},
		{remoteconnect.DeviceGrant{Scope: RoleViewer}, `{"path":"/arbitrary"}`},
	} {
		if _, err := remoteWorkspaceList(context.Background(), tc.grant, json.RawMessage(tc.payload), list); err == nil {
			t.Fatal("unauthorized operation accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := remoteWorkspaceList(ctx, remoteconnect.DeviceGrant{Scope: RoleViewer}, json.RawMessage("null"), list); err == nil {
		t.Fatal("canceled operation accepted")
	}
	if calls != 2 {
		t.Fatal("unauthorized request read the workspace store")
	}
}
