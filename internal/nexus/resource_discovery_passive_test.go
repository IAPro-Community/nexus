package nexus

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

type passiveResourceProbeDriver struct {
	*driver.FakeDriver
	detectCalls atomic.Int32
	capsCalls   atomic.Int32
}

func (d *passiveResourceProbeDriver) ProviderID() string { return "codex" }

func (d *passiveResourceProbeDriver) Detect(context.Context) (model.DetectionResult, error) {
	d.detectCalls.Add(1)
	return model.DetectionResult{Installed: true}, nil
}

func (d *passiveResourceProbeDriver) EffectiveCaps(context.Context, model.Profile) driver.EffectiveCapabilities {
	d.capsCalls.Add(1)
	return driver.EffectiveCapabilities{}
}

func TestManagerResourceProjectionDoesNotProbeProvider(t *testing.T) {
	monitoringSelectionEnv(t)
	seedMonitoringSelectionProfile(t, "codex", "manager-passive", 55)
	n := openTestNexus(t)
	probe := &passiveResourceProbeDriver{FakeDriver: driver.NewFakeDriver()}
	drivers := driver.NewRegistry()
	drivers.Register(probe)
	n.drivers = drivers

	accounts, err := n.ListManagerResourcesContext(context.Background())
	if err != nil {
		t.Fatalf("ListManagerResourcesContext: %v", err)
	}
	if len(accounts) != 1 || accounts[0].Profile != "manager-passive" {
		t.Fatalf("manager projection lost local account state: %+v", accounts)
	}
	if probe.detectCalls.Load() != 0 || probe.capsCalls.Load() != 0 {
		t.Fatalf("passive manager projection called provider detection=%d capability probes=%d", probe.detectCalls.Load(), probe.capsCalls.Load())
	}

	if _, err := n.ListResourcesContext(context.Background()); err != nil {
		t.Fatalf("active ListResourcesContext: %v", err)
	}
	if probe.detectCalls.Load() == 0 || probe.capsCalls.Load() == 0 {
		t.Fatalf("active Workspace projection did not use provider discovery: detection=%d capabilities=%d", probe.detectCalls.Load(), probe.capsCalls.Load())
	}
}
