package web

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestWriteAgentConflictClassifiesRequiredResourceSelection(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeAgentConflict(recorder, &testError{message: "REQUIRED_RESOURCE_SELECTION: choose a resource"})
	if recorder.Code != 409 {
		t.Fatalf("status=%d, want 409", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"code":"REQUIRED_RESOURCE_SELECTION"`) {
		t.Fatalf("body=%s, missing stable resource-selection code", body)
	}
}

func TestWriteAgentConflictMarksPromptWriteFailureUnconfirmed(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := fmt.Errorf("%w: broken pipe", nexus.ErrPromptSubmit)
	writeAgentConflict(recorder, err)
	if recorder.Code != 409 {
		t.Fatalf("status=%d, want 409", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"code":"DELIVERY_UNKNOWN"`) {
		t.Fatalf("body=%s, missing delivery-unknown code", recorder.Body.String())
	}
}

type testError struct{ message string }

func (e *testError) Error() string { return e.message }
