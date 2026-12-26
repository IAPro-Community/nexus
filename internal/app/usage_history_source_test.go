package app

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/web"
)

func TestManagerURL(t *testing.T) {
	if got := managerURL(web.ListenState{URL: "http://127.0.0.1:1/", BootstrapToken: "t"}); got != "http://127.0.0.1:1/manager#nexus_bootstrap=t" {
		t.Errorf("url=%q", got)
	}
	if got := managerURL(web.ListenState{URL: "http://10.0.0.1:1", BootstrapToken: "t", ManagerInternal: true}); got != "http://10.0.0.1:1/manager" {
		t.Errorf("internal url=%q", got)
	}
}
