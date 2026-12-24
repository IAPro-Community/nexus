package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestResetControllerContract(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	client, srv, csrf := csrfClient(t)
	url := srv.URL() + "/api/v1/capacity/resets"
	for _, tc := range []struct {
		body              string
		anonymous, noCSRF bool
		status            int
	}{
		{"", true, true, 401}, {"", false, true, 200},
		{`{"operation":"policy","policy":{"revision":0,"automatic":true}}`, false, true, 403},
		{`{"operation":"browser","accounts":["claude:missing"]}`, false, false, 400},
		{`{"operation":"browser","all":true}`, false, false, 400},
		{`{"operation":"preview","all":true,"allowClaudeOnce":true}`, false, false, 400},
		{`{"operation":"list"}{}`, false, false, 400},
		{`{"operation":"apply","token":"expired"}`, false, false, 409},
	} {
		method := "GET"
		if tc.body != "" {
			method = "POST"
		}
		c := client
		if tc.anonymous {
			c = &http.Client{}
		}
		req, err := http.NewRequest(method, url, strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if !tc.noCSRF {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Errorf("request %+v returned %d", tc, resp.StatusCode)
		}
		if tc.status == 200 && !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
			t.Error("reset data cacheable")
		}
	}
}
