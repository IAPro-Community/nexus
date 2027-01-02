package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/desktopcmd"
)

func TestHandleDesktopCommandDispatchesWorkspaceChatDraft(t *testing.T) {
	var received desktopcmd.Command
	desktopcmd.SetHandler(func(command desktopcmd.Command) bool {
		received = command
		return true
	})
	t.Cleanup(func() { desktopcmd.SetHandler(nil) })

	handler := NewNexusHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/desktop/commands", strings.NewReader(
		`{"action":"open-chat","draft":"investigar falha do CI","project_id":"project-1"}`,
	))
	response := httptest.NewRecorder()
	handler.handleDesktopCommand(response, req)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	if received.Action != desktopcmd.ActionOpenChat || received.Draft != "investigar falha do CI" || received.ProjectID != "project-1" {
		t.Fatalf("unexpected dispatched command: %+v", received)
	}
	if strings.Contains(response.Body.String(), received.Draft) {
		t.Fatal("desktop command response must not echo the private draft")
	}
}

func TestHandleDesktopCommandRejectsInvalidDrafts(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "draft exceeds character limit",
			body: `{"action":"open-chat","draft":"` + strings.Repeat("x", 8001) + `"}`,
		},
		{
			name: "draft sent with another action",
			body: `{"action":"new-agent","draft":"keep this local to chat"}`,
		},
		{
			name: "project sent with another action",
			body: `{"action":"new-agent","project_id":"project-1"}`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			desktopcmd.SetHandler(func(desktopcmd.Command) bool {
				t.Fatal("invalid command must not reach the Desktop handler")
				return false
			})
			t.Cleanup(func() { desktopcmd.SetHandler(nil) })

			handler := NewNexusHandler(nil)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/desktop/commands", strings.NewReader(testCase.body))
			response := httptest.NewRecorder()
			handler.handleDesktopCommand(response, req)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d: %s", response.Code, response.Body.String())
			}
		})
	}
}
