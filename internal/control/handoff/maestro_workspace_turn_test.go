package handoff

import "testing"

func TestMaestroWorkspaceTurnRequiresCapability(t *testing.T) {
	var init maestroBridgeInit
	init.ProtocolVersion = maestroBridgeProtocolVersion
	if _, err := maestroWorkspaceTurnMethod(init); err == nil {
		t.Fatal("missing capability accepted")
	}
	init.Capabilities.WorkspaceTurnPrepare = true
	if method, err := maestroWorkspaceTurnMethod(init); err != nil || method != "workspace.turn.prepare" {
		t.Fatalf("method = %q, error = %v", method, err)
	}
	init.ProtocolVersion++
	if _, err := maestroWorkspaceTurnMethod(init); err == nil {
		t.Fatal("unsupported protocol accepted")
	}
}
