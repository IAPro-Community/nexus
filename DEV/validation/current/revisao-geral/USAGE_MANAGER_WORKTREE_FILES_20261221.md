# Worktree file inventory — 2026-12-21

Branch: `release/v1.0.0`
HEAD: `dd2b591053e85891917fabc913f28ddd7b262667`
Visible status entries: 360
Excluded local settings entries: 1 (`.grok/**`, contents not read)

This is a status snapshot of the shared dirty worktree. It includes work that predated this final validation pass and does not attribute ownership to a specific agent or session.

| Git status | Path |
|---|---|
| ` M` | `DEV/HANDOFF.md` |
| ` M` | `DEV/INDEX.md` |
| ` M` | `DEV/VERIFY.md` |
| ` M` | `DEV/WORKLOG.md` |
| ` M` | `DEV/validation/FRONTEND_HISTORY.md` |
| ` M` | `DEV/validation/FRONTEND_LATEST.md` |
| ` M` | `docs/architecture/manager-accounts.md` |
| ` M` | `docs/architecture/manager-reference-matrix.md` |
| ` M` | `docs/architecture/providers.md` |
| ` M` | `docs/architecture/quota/EXTERNAL_USAGE_AND_PUBLIC_STATUS.md` |
| ` M` | `docs/architecture/quota/TEAM_CAPACITY_FOLLOWUP.md` |
| ` M` | `docs/architecture/quota/legacy-cache-migration.md` |
| ` M` | `docs/architecture/resource-routing.md` |
| ` M` | `docs/architecture/usage-quota.md` |
| ` M` | `internal/app/app.go` |
| ` M` | `internal/app/busy_failover.go` |
| ` M` | `internal/app/busy_failover_test.go` |
| ` M` | `internal/app/cmd_help_test.go` |
| ` M` | `internal/app/cmd_usage.go` |
| ` M` | `internal/app/control_cmd.go` |
| ` M` | `internal/app/fail_closed_quota_test.go` |
| ` M` | `internal/control/driver/agy_driver.go` |
| ` M` | `internal/control/driver/claude_driver.go` |
| ` M` | `internal/control/driver/codex_driver.go` |
| ` M` | `internal/control/driver/cursor_driver.go` |
| ` M` | `internal/control/driver/driver.go` |
| ` M` | `internal/control/driver/opencode_driver.go` |
| ` M` | `internal/control/driver/structured_command.go` |
| ` M` | `internal/control/driver/zcode_driver.go` |
| ` M` | `internal/control/handoff/account.go` |
| ` M` | `internal/control/handoff/context.go` |
| ` M` | `internal/control/handoff/handoff_test.go` |
| ` M` | `internal/control/handoff/service.go` |
| ` M` | `internal/control/host/session_discovery.go` |
| ` M` | `internal/control/host/session_discovery_test.go` |
| ` M` | `internal/control/launcher/launcher.go` |
| ` M` | `internal/control/launcher/launcher_test.go` |
| ` M` | `internal/control/launcher/sandbox_command.go` |
| ` M` | `internal/control/launcher/sandbox_run.go` |
| ` M` | `internal/control/registry/cleanup.go` |
| ` M` | `internal/control/registry/registry.go` |
| ` M` | `internal/control/web/handlers_agent_director.go` |
| ` M` | `internal/control/web/handlers_git.go` |
| ` M` | `internal/control/web/handlers_git_index_test.go` |
| ` M` | `internal/control/web/handlers_manager_report.go` |
| ` M` | `internal/control/web/handlers_resources.go` |
| ` M` | `internal/control/web/handlers_workspace_chat_promote.go` |
| ` M` | `internal/control/web/handlers_workspace_chat_promote_test.go` |
| ` M` | `internal/control/web/handlers_workspace_chat_run.go` |
| ` M` | `internal/control/web/handlers_workspace_chat_run_test.go` |
| ` M` | `internal/control/web/manager_role_test.go` |
| ` M` | `internal/control/web/routes.go` |
| ` M` | `internal/control/web/server.go` |
| ` M` | `internal/core/config/config.go` |
| ` M` | `internal/core/cooldown/cooldown.go` |
| ` M` | `internal/core/fallback/fallback.go` |
| ` M` | `internal/core/model/types.go` |
| ` M` | `internal/core/provider/adapters/agy/agy.go` |
| ` M` | `internal/core/provider/adapters/agy/identity_test.go` |
| ` M` | `internal/core/provider/adapters/claude/claude.go` |
| ` M` | `internal/core/provider/adapters/codex/app_server_usage.go` |
| ` M` | `internal/core/provider/adapters/codex/app_server_usage_test.go` |
| ` M` | `internal/core/provider/adapters/codex/codex.go` |
| ` M` | `internal/core/provider/adapters/codex/unified_resume.go` |
| ` M` | `internal/core/provider/adapters/codex/usage_test.go` |
| ` M` | `internal/core/provider/adapters/cursor/cursor.go` |
| ` M` | `internal/core/provider/adapters/opencode/opencode.go` |
| ` M` | `internal/core/provider/adapters/zcode/zcode.go` |
| ` M` | `internal/core/quota/eligibility.go` |
| ` M` | `internal/core/quota/eligibility_test.go` |
| ` M` | `internal/core/quota/quota.go` |
| ` M` | `internal/core/quota/view_builder.go` |
| ` M` | `internal/core/scheduler/codex_stale_selection_test.go` |
| ` M` | `internal/core/scheduler/rotation.go` |
| ` M` | `internal/core/scheduler/scheduler.go` |
| ` M` | `internal/core/scheduler/scheduler_test.go` |
| ` M` | `internal/localization/locales/active.en.json` |
| ` M` | `internal/localization/locales/active.es.json` |
| ` M` | `internal/localization/locales/active.pt-BR.json` |
| ` M` | `internal/nexus/agent_projection_service.go` |
| ` M` | `internal/nexus/capacity_recommendation_bridge_test.go` |
| ` M` | `internal/nexus/capacitymonitor/monitor_test.go` |
| ` M` | `internal/nexus/config.go` |
| ` M` | `internal/nexus/continuity_controller.go` |
| ` M` | `internal/nexus/continuity_controller_test.go` |
| ` M` | `internal/nexus/eligibility_bridge.go` |
| ` M` | `internal/nexus/execution_preview_test.go` |
| ` M` | `internal/nexus/intelligence/openai_provider.go` |
| ` M` | `internal/nexus/intelligence/openai_provider_test.go` |
| ` M` | `internal/nexus/intelligence_provider.go` |
| ` M` | `internal/nexus/mission_execution.go` |
| ` M` | `internal/nexus/mission_isolation_fallback_test.go` |
| ` M` | `internal/nexus/mission_revision_test.go` |
| ` M` | `internal/nexus/quota_monitor.go` |
| ` M` | `internal/nexus/quota_monitor_dispatch_test.go` |
| ` M` | `internal/nexus/quota_monitor_service.go` |
| ` M` | `internal/nexus/quota_monitor_test.go` |
| ` M` | `internal/nexus/quota_pattern_continuity.go` |
| ` M` | `internal/nexus/quota_pattern_continuity_test.go` |
| ` M` | `internal/nexus/resource_discovery.go` |
| ` M` | `internal/nexus/resource_recommendation.go` |
| ` M` | `internal/nexus/resource_recommendation_test.go` |
| ` M` | `internal/nexus/runtime_application.go` |
| ` M` | `internal/nexus/runtime_routing_test.go` |
| ` M` | `internal/nexus/sandbox_projection.go` |
| ` M` | `internal/nexus/sandbox_session.go` |
| ` M` | `internal/nexus/scheduler.go` |
| ` M` | `internal/nexus/scheduler_test.go` |
| ` M` | `internal/nexus/single_turn_delegate.go` |
| ` M` | `internal/nexus/sticky_affinity_test.go` |
| ` M` | `internal/nexus/store/manager_assignments.go` |
| ` M` | `internal/nexus/store/manager_assignments_test.go` |
| ` M` | `internal/nexus/store/manager_metrics.go` |
| ` M` | `internal/nexus/store/manager_metrics_test.go` |
| ` M` | `internal/nexus/store/manager_report.go` |
| ` M` | `internal/nexus/store/manager_report_test.go` |
| ` M` | `internal/nexus/store/workspace_chat.go` |
| ` M` | `internal/nexus/store/workspace_chat_test.go` |
| ` M` | `internal/profile/profile.go` |
| ` M` | `internal/profile/scope.go` |
| ` M` | `internal/profile/usage.go` |
| ` M` | `internal/runtime/runtime.go` |
| ` M` | `internal/tui/locale_testmain_test.go` |
| ` M` | `internal/tui/usage_modals_locale_test.go` |
| ` M` | `internal/tui/usage_table.go` |
| ` M` | `internal/tui/usage_table_locale_test.go` |
| ` M` | `internal/tui/usage_table_remove.go` |
| ` M` | `internal/tui/usage_table_resets_test.go` |
| ` M` | `internal/tui/usage_table_rows.go` |
| ` M` | `internal/tui/usage_table_test.go` |
| ` M` | `internal/tui/usage_table_view.go` |
| ` M` | `web/scripts/e2e-manager-reports.mjs` |
| ` M` | `web/src/app/ManagerPanelApp.tsx` |
| ` M` | `web/src/design-system/primitives/ContextDrawer.tsx` |
| ` M` | `web/src/features/hud/HudSizeControls.module.scss` |
| ` M` | `web/src/features/usage/ManagerAccountsPanel.module.scss` |
| ` M` | `web/src/features/usage/ManagerAccountsPanel.test.tsx` |
| ` M` | `web/src/features/usage/ManagerAccountsPanel.tsx` |
| ` M` | `web/src/features/usage/ManagerReportsPanel.tsx` |
| ` M` | `web/src/features/usage/UsageAccountCard.tsx` |
| ` M` | `web/src/features/usage/UsageSurface.tsx` |
| ` M` | `web/src/features/usage/managerAccountsModel.test.ts` |
| ` M` | `web/src/features/usage/managerAccountsModel.ts` |
| ` M` | `web/src/features/usage/managerReportModel.test.ts` |
| ` M` | `web/src/features/usage/managerReportModel.ts` |
| ` M` | `web/src/features/usage/usageModel.test.ts` |
| ` M` | `web/src/features/usage/usageModel.ts` |
| ` M` | `web/src/features/work/featureAnnouncements.test.ts` |
| ` M` | `web/src/features/work/featureAnnouncements.ts` |
| ` M` | `web/src/features/work/featureReveal.test.ts` |
| ` M` | `web/src/features/work/featureReveal.ts` |
| ` M` | `web/src/features/work/featureTourAnchors.test.ts` |
| ` M` | `web/src/features/work/featureTourDefinitions.ts` |
| ` M` | `web/src/i18n/locales/en.ts` |
| ` M` | `web/src/i18n/locales/es.ts` |
| ` M` | `web/src/i18n/locales/pt-BR.ts` |
| ` M` | `web/src/nexus/ResourcePicker.tsx` |
| ` M` | `web/src/nexus/api.ts` |
| ` M` | `web/src/typeDefs/usage.ts` |
| `??` | `DEV/plans/GOAL_USAGE_MANAGER.md` |
| `??` | `DEV/plans/usage_manager_queue.py` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_DESKTOP.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_EMPTY_LIMIT.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_LIMIT_RESET.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_MANAGER_DETAIL_SYNTHETIC.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_MOBILE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_PICKER_SYNTHETIC.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_SHARED_SYNTHETIC.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_TTL_DESKTOP.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_TTL_MOBILE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_TTL_STALE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_UNLIMITED_REPROBE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_19_MOBILE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_20261218.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_25_LINT_BASE.txt` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_25_LINT_BASE_FULL.txt` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_26_MANAGER_EN_DESKTOP.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_26_MANAGER_EN_MOBILE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_26_MANAGER_ES_DESKTOP.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_26_MANAGER_ES_MOBILE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_26_MANAGER_PT-BR_DESKTOP.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_26_MANAGER_PT-BR_MOBILE.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_ACCOUNT_SMOKE_20261221/README.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_BASELINE_SHA256.txt` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_DESIGN_SYSTEM.json` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/README.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/manager-en-390x844.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/manager-en-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/manager-es-390x844.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/manager-es-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/manager-pt-BR-390x844.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/manager-pt-BR-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/README.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/read_only_quota_probe.go.txt` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_QUALITY_20261221/README.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/README.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/SHA256SUMS` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/manager-en-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/manager-en-mobile.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/manager-es-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/manager-es-mobile.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/manager-pt-BR-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2108Z/manager-pt-BR-mobile.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/README.md` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/SHA256SUMS` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/manager-en-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/manager-en-mobile.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/manager-es-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/manager-es-mobile.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/manager-pt-BR-desktop.png` |
| `??` | `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/manager-pt-BR-mobile.png` |
| `??` | `docs/superpowers/plans/2026-12-18-usage-manager.md` |
| `??` | `internal/app/busy_alias_identity_test.go` |
| `??` | `internal/app/containment_testmain_linux_test.go` |
| `??` | `internal/app/control_admission_preview_linux_test.go` |
| `??` | `internal/app/control_admission_test.go` |
| `??` | `internal/app/model_selection_test.go` |
| `??` | `internal/app/monitoring_policy_test.go` |
| `??` | `internal/control/driver/monitoring_policy_test.go` |
| `??` | `internal/control/handoff/account_generation_barrier_test.go` |
| `??` | `internal/control/handoff/account_stop_barrier_test.go` |
| `??` | `internal/control/handoff/continuity.go` |
| `??` | `internal/control/handoff/continuity_claim_test.go` |
| `??` | `internal/control/handoff/continuity_monitoring_race_test.go` |
| `??` | `internal/control/handoff/continuity_rollback_test.go` |
| `??` | `internal/control/handoff/continuity_session_id_test.go` |
| `??` | `internal/control/handoff/handoff_pty_test.go` |
| `??` | `internal/control/handoff/monitoring_policy_test.go` |
| `??` | `internal/control/launcher/admission_process_test.go` |
| `??` | `internal/control/launcher/containment_barrier_test.go` |
| `??` | `internal/control/launcher/containment_red_test.go` |
| `??` | `internal/control/launcher/containment_release_test.go` |
| `??` | `internal/control/launcher/monitoring_policy_test.go` |
| `??` | `internal/control/launcher/monitoring_process_test.go` |
| `??` | `internal/control/launcher/sandbox_admission_test.go` |
| `??` | `internal/control/launcher/sandbox_contained_linux.go` |
| `??` | `internal/control/launcher/sandbox_contained_other.go` |
| `??` | `internal/control/launcher/sandbox_contained_other_test.go` |
| `??` | `internal/control/launcher/sandbox_crash_window_test.go` |
| `??` | `internal/control/launcher/sandbox_prestart_linux_test.go` |
| `??` | `internal/control/registry/cleanup_continuity_test.go` |
| `??` | `internal/control/registry/continuity_claim.go` |
| `??` | `internal/control/registry/continuity_claim_test.go` |
| `??` | `internal/control/registry/continuity_cleanup_test.go` |
| `??` | `internal/control/registry/continuity_recovery.go` |
| `??` | `internal/control/registry/continuity_recovery_test.go` |
| `??` | `internal/control/web/handlers_manager_history.go` |
| `??` | `internal/control/web/handlers_manager_history_test.go` |
| `??` | `internal/control/web/handlers_manager_manual_report_test.go` |
| `??` | `internal/control/web/handlers_manager_subscriptions.go` |
| `??` | `internal/control/web/handlers_manager_subscriptions_test.go` |
| `??` | `internal/control/web/handlers_profile_monitoring.go` |
| `??` | `internal/control/web/handlers_profile_monitoring_test.go` |
| `??` | `internal/control/web/handlers_workspace_chat_promote_race_test.go` |
| `??` | `internal/control/web/monitoring_config_apply_test.go` |
| `??` | `internal/core/containment/containment.go` |
| `??` | `internal/core/containment/containment_other.go` |
| `??` | `internal/core/containment/containment_subreaper_linux.go` |
| `??` | `internal/core/containment/proc_linux.go` |
| `??` | `internal/core/containment/run_linux.go` |
| `??` | `internal/core/containment/run_other.go` |
| `??` | `internal/core/containment/supervisor_linux.go` |
| `??` | `internal/core/containment/supervisor_linux_test.go` |
| `??` | `internal/core/containment/sysproc_linux.go` |
| `??` | `internal/core/containment/verify_linux_test.go` |
| `??` | `internal/core/cooldown/concurrent_process_test.go` |
| `??` | `internal/core/cooldown/cooldown_lock_unix.go` |
| `??` | `internal/core/cooldown/cooldown_lock_windows.go` |
| `??` | `internal/core/fallback/admission_descendant_unix_test.go` |
| `??` | `internal/core/fallback/admission_direct_crash_unix_test.go` |
| `??` | `internal/core/fallback/admission_policy_test.go` |
| `??` | `internal/core/fallback/contained_direct_linux_test.go` |
| `??` | `internal/core/fallback/containment_testmain_linux_test.go` |
| `??` | `internal/core/fallback/model_selection_test.go` |
| `??` | `internal/core/fallback/monitoring_policy_test.go` |
| `??` | `internal/core/profilepolicy/admission.go` |
| `??` | `internal/core/profilepolicy/admission_clear_linux_test.go` |
| `??` | `internal/core/profilepolicy/admission_containment_linux_test.go` |
| `??` | `internal/core/profilepolicy/admission_descendant_scope_linux_test.go` |
| `??` | `internal/core/profilepolicy/admission_handoff_missing_profile_test.go` |
| `??` | `internal/core/profilepolicy/admission_handoff_partial_process_test.go` |
| `??` | `internal/core/profilepolicy/admission_hardening_test.go` |
| `??` | `internal/core/profilepolicy/admission_identity_linux_test.go` |
| `??` | `internal/core/profilepolicy/admission_liveness_unix.go` |
| `??` | `internal/core/profilepolicy/admission_liveness_windows.go` |
| `??` | `internal/core/profilepolicy/admission_opaque_window_test.go` |
| `??` | `internal/core/profilepolicy/admission_operator.go` |
| `??` | `internal/core/profilepolicy/admission_process_linux.go` |
| `??` | `internal/core/profilepolicy/admission_process_other.go` |
| `??` | `internal/core/profilepolicy/admission_process_windows.go` |
| `??` | `internal/core/profilepolicy/admission_regression_test.go` |
| `??` | `internal/core/profilepolicy/admission_test.go` |
| `??` | `internal/core/profilepolicy/monitoring.go` |
| `??` | `internal/core/profilepolicy/monitoring_test.go` |
| `??` | `internal/core/provider/adapters/zcode/admission_regression_test.go` |
| `??` | `internal/core/quota/model_requirement.go` |
| `??` | `internal/core/quota/view_unmeasured_test.go` |
| `??` | `internal/core/scheduler/alias_exhaustion_test.go` |
| `??` | `internal/core/scheduler/alias_identity_test.go` |
| `??` | `internal/core/scheduler/alias_regression_test.go` |
| `??` | `internal/core/scheduler/alias_representative_test.go` |
| `??` | `internal/core/scheduler/aliases.go` |
| `??` | `internal/core/scheduler/eligibility_parity_test.go` |
| `??` | `internal/core/scheduler/rotation_exhausted_test.go` |
| `??` | `internal/core/scheduler/rotation_identity_scope_test.go` |
| `??` | `internal/core/scheduler/rotation_process_test.go` |
| `??` | `internal/core/usagegen/scope.go` |
| `??` | `internal/core/usagegen/scope_lock_unix.go` |
| `??` | `internal/core/usagegen/scope_lock_windows.go` |
| `??` | `internal/core/usagegen/scope_process_test.go` |
| `??` | `internal/core/usagegen/scope_test.go` |
| `??` | `internal/nexus/continuity_alias_identity_test.go` |
| `??` | `internal/nexus/continuity_cooldown_discovery_test.go` |
| `??` | `internal/nexus/continuity_eligibility_gate_test.go` |
| `??` | `internal/nexus/continuity_eligibility_parity_test.go` |
| `??` | `internal/nexus/continuity_final_revalidation_test.go` |
| `??` | `internal/nexus/continuity_guard_test.go` |
| `??` | `internal/nexus/continuity_lineage_cooldown_test.go` |
| `??` | `internal/nexus/continuity_merge_cooldown_test.go` |
| `??` | `internal/nexus/continuity_merge_scope_test.go` |
| `??` | `internal/nexus/monitoring_policy_test.go` |
| `??` | `internal/nexus/monitoring_selection_test.go` |
| `??` | `internal/nexus/store/manager_history.go` |
| `??` | `internal/nexus/store/manager_manual_subscriptions.go` |
| `??` | `internal/nexus/store/manager_manual_subscriptions_test.go` |
| `??` | `internal/nexus/store/migrations/0052_manager_history.sql` |
| `??` | `internal/nexus/store/migrations/0053_manager_manual_subscriptions.sql` |
| `??` | `internal/nexus/store/settings_cas.go` |
| `??` | `internal/profile/admission_generation_test.go` |
| `??` | `internal/profile/admission_regression_test.go` |
| `??` | `internal/profile/monitoring_usage_test.go` |
| `??` | `internal/profile/usage_creation_integrity_test.go` |
| `??` | `internal/profile/usage_generation_test.go` |
| `??` | `internal/profile/usage_legacy_cache_test.go` |
| `??` | `internal/runtime/containment_testmain_linux_test.go` |
| `??` | `internal/runtime/monitoring_containment_linux_test.go` |
| `??` | `internal/runtime/monitoring_context_other_test.go` |
| `??` | `internal/testutil/usage_fixture.go` |
| `??` | `internal/testutil/usage_fixture_test.go` |
| `??` | `internal/tui/usage_generation_test.go` |
| `??` | `internal/tui/usage_observed_window_test.go` |
| `??` | `internal/tui/usage_refresh_regressions_test.go` |
| `??` | `internal/tui/usage_refresh_wave_test.go` |
| `??` | `internal/tui/usage_table_regression_test.go` |
| `??` | `internal/tui/usage_window_absence_cases_test.go` |
| `??` | `internal/tui/usage_window_absence_test.go` |
| `??` | `internal/tui/usage_windowcells.go` |
| `??` | `testdata/usage-manager.json` |
| `??` | `web/src/features/usage/ManagerAccountsPanel.reveal.test.tsx` |
| `??` | `web/src/features/usage/ManagerAccountsPanel.sync.test.tsx` |
| `??` | `web/src/features/usage/ManagerCycleHeatmap.module.scss` |
| `??` | `web/src/features/usage/ManagerCycleHeatmap.test.tsx` |
| `??` | `web/src/features/usage/ManagerCycleHeatmap.tsx` |
| `??` | `web/src/features/usage/ManagerHistoryPanel.tsx` |
| `??` | `web/src/features/usage/ManagerManualSubscriptions.tsx` |
| `??` | `web/src/features/usage/ManagerReportGroups.module.scss` |
| `??` | `web/src/features/usage/ManagerReportGroups.test.tsx` |
| `??` | `web/src/features/usage/ManagerReportGroups.tsx` |
| `??` | `web/src/features/usage/UsageAccountCard.test.tsx` |
| `??` | `web/src/nexus/ResourcePicker.test.tsx` |
