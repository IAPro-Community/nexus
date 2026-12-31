package desktopcmd

import (
	"strings"
	"testing"
)

func TestDispatchPreservesCommandPayload(t *testing.T) {
	var received Command
	SetHandler(func(command Command) bool {
		received = command
		return true
	})
	t.Cleanup(func() { SetHandler(nil) })

	if !Dispatch(Command{Action: " open-chat ", Draft: "  investigate this issue  ", ProjectID: " project-1 "}) {
		t.Fatal("expected the registered Desktop handler to accept the command")
	}
	if received.Action != ActionOpenChat {
		t.Fatalf("expected normalized action %q, got %q", ActionOpenChat, received.Action)
	}
	if received.Draft != "  investigate this issue  " {
		t.Fatalf("expected the draft to be preserved exactly, got %q", received.Draft)
	}
	if received.ProjectID != "project-1" {
		t.Fatalf("expected the target project to be normalized, got %q", received.ProjectID)
	}
}

func TestValidateBoundsAndScopesChatContext(t *testing.T) {
	tests := []struct {
		name    string
		command Command
		wantErr error
	}{
		{
			name:    "unknown action",
			command: Command{Action: "quit"},
			wantErr: ErrUnknownAction,
		},
		{
			name:    "draft limit counts unicode characters",
			command: Command{Action: ActionOpenChat, Draft: strings.Repeat("界", 8001)},
			wantErr: ErrDraftTooLong,
		},
		{
			name:    "project id limit",
			command: Command{Action: ActionOpenChat, ProjectID: strings.Repeat("p", 257)},
			wantErr: ErrProjectIDTooLong,
		},
		{
			name:    "only chat accepts project context",
			command: Command{Action: ActionNewAgent, ProjectID: "project-1"},
			wantErr: ErrChatContextForOther,
		},
		{
			name:    "a session needs its id",
			command: Command{Action: ActionOpenRuntime},
			wantErr: ErrInvalidRuntimeID,
		},
		{
			name:    "a session id is not free text",
			command: Command{Action: ActionOpenRuntime, RuntimeID: "rt-1; rm"},
			wantErr: ErrInvalidRuntimeID,
		},
		{
			name:    "only a session takes a runtime id",
			command: Command{Action: ActionOpenChat, RuntimeID: "rt-1"},
			wantErr: ErrInvalidRuntimeID,
		},
		{
			name:    "a known session id passes",
			command: Command{Action: ActionOpenRuntime, RuntimeID: "rt-0a1b.2:3_4"},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Validate(testCase.command)
			if err != testCase.wantErr {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
		})
	}
}
