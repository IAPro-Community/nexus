package handoff

import (
	"context"
	"fmt"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// LaunchPort is the narrow runtime boundary required by handoff. It keeps
// account/context transfer independent from the concrete launcher singleton.
type LaunchPort interface {
	Launch(context.Context, launcher.LaunchOptions) (*registry.RuntimeSession, error)
}

// Dependencies are the owned control-plane dependencies for a handoff flow.
// Callers should provide the same registry and launcher used by their Nexus
// application instance.
type Dependencies struct {
	Registry *registry.Registry
	Drivers  *driver.Registry
	Launcher LaunchPort
}

// Service coordinates account and context handoffs with explicit ownership.
type Service struct {
	registry *registry.Registry
	drivers  *driver.Registry
	launcher LaunchPort
}

func NewService(deps Dependencies) *Service {
	if deps.Registry == nil {
		deps.Registry = registry.DefaultRegistry()
	}
	if deps.Drivers == nil {
		deps.Drivers = driver.DefaultRegistry()
	}
	if deps.Launcher == nil {
		deps.Launcher = launcher.Default()
	}
	return &Service{registry: deps.Registry, drivers: deps.Drivers, launcher: deps.Launcher}
}

// ReconcileContinuity applies the durable Registry decision and repairs the
// idempotent lineage file when a live successor is found. It never launches a
// process or attaches an interactive client.
func (s *Service) ReconcileContinuity(runtimeID string) (registry.ContinuityRecovery, error) {
	recovery, err := s.registry.ReconcileContinuity(runtimeID)
	if err != nil || recovery.Successor == nil || recovery.Operation.LineageID == "" {
		return recovery, err
	}
	source, sourceErr := s.registry.GetAuthoritative(runtimeID)
	if sourceErr != nil {
		return recovery, fmt.Errorf("reconciled successor but cannot read source lineage identity: %w", sourceErr)
	}
	lineageType := "ACCOUNT_HANDOFF"
	switch recovery.Operation.Kind {
	case "context":
		lineageType = "CONTEXT_HANDOFF"
	case "rollback":
		lineageType = "ROLLBACK"
	}
	createdAt := recovery.Operation.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	if err := RecordLineage(LineageRecord{
		LineageID:               recovery.Operation.LineageID,
		SourceRuntimeID:         source.RuntimeID,
		SourceProviderSessionID: source.ProviderSessionID,
		TargetRuntimeID:         recovery.Successor.RuntimeID,
		TargetProviderSessionID: recovery.Successor.ProviderSessionID,
		Type:                    lineageType,
		CreatedAt:               createdAt,
		CheckpointID:            recovery.Operation.CheckpointID,
	}); err != nil {
		return recovery, fmt.Errorf("reconciled live successor but could not persist handoff lineage: %w", err)
	}
	return recovery, nil
}

// ReconcilePendingContinuities is the startup entry point. Its registry pass
// is read-only with respect to processes; it only adopts live registered
// successors or clears provably pre-launch abandoned operations.
func (s *Service) ReconcilePendingContinuities() ([]registry.ContinuityRecovery, error) {
	recoveries, err := s.registry.ReconcilePendingContinuities()
	if err != nil {
		return recoveries, err
	}
	for i := range recoveries {
		recovery := recoveries[i]
		if recovery.Successor == nil || recovery.Operation.LineageID == "" {
			continue
		}
		if _, err := s.ReconcileContinuity(recovery.Operation.SourceRuntimeID); err != nil {
			return recoveries, err
		}
	}
	return recoveries, nil
}

func defaultService() *Service {
	return NewService(Dependencies{})
}
