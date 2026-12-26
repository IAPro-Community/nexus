# Optional product capabilities — default ON

## Contract

Nexus is a session-first Agent/terminal workspace. Projects, persistent Agents,
Direct, PTY/ConPTY, provider accounts, remote control, authenticated access,
manual layout persistence, basic Browser, runtime health, and runtime attention
remain core. They do not depend on the optional-feature switch.

The implementation and persisted records of optional capabilities are retained.
No migration deletes their data. The server is authoritative; neither a
client request, old frontend build, nor localStorage may grant execution.

Every registered capability is ON by default (owner decision, 2026-12-26). The
effective value comes from the first rule that applies:

1. `NEXUS_FEATURES_ENABLED` set to anything but `true`: everything is OFF.
2. `NEXUS_FEATURE_<KEY>` set: `true` is ON, any other value is OFF. Settings
   shows the switch locked.
3. The choice saved in Settings > Features (`features.json` in the data folder).
4. Default: ON.

An unknown key is always OFF. A `features.json` that cannot be read turns the
capabilities without an environment value OFF, so nothing the user turned off
comes back by accident.

| Key | Scope |
| --- | --- |
| COMPOSER | Composer admission and editing |
| FLOW | Flow creation/editing/compile and plan execution admission |
| MISSIONS | Mission admission, dispatch, recovery, workers and schedules |
| PARALLEL_CHALLENGE | Parallel comparison operation |
| COMPARISON_LAB | Comparison/campaign mutations and UI |
| VOICE_ACTIONS | Voice settings, transcription and capture UI |
| NEX_PROACTIVITY | Optional proactive suggestions; basic Nex remains |
| DESIGN_INSPECT | Advanced design inspection |
| VISUAL_DIFF | Visual comparison |
| SMART_LAYOUTS | Automatic arrangement, not manual splits or layout storage |
| DEVICE_PREVIEW | Browser device presets/viewport action, not ordinary browsing |

On the first start with MISSIONS on by default, existing active runs are
paused and pending schedules are preserved. If work exists or startup cannot
verify it, Missions stays off and the Settings screen explains the hold. A
failed settings write also applies an in-process hold so recovery and admission
remain closed for that process. Enabling Missions requires explicit
confirmation whenever an active run, a run held by this gate, or a pending
schedule could resume and consume provider quota. Runs already paused remain
paused and can be resumed from the Missions surface. Later restarts recover
active work only after the user has enabled Missions.

## Runtime contract

The authenticated endpoint `GET /api/v1/system/features` returns the effective
global switch, the boolean capabilities, who decided each one (`sources`),
and whether Missions work is held for confirmation, with
`Cache-Control: no-store`. `PUT {"feature": "FLOW", "enabled": false}`
saves one choice; it needs the controller role and CSRF token, and answers 409
for a value fixed by the environment. The server applies it at once. Web,
desktop and mobile use the same bundle and
load the snapshot before the authenticated workspace/HUD is mounted.
An unavailable, older or malformed host fails closed for optional capabilities.
Restart the host after changing its environment. Clients reload the page after
Composer, Flow or Missions change, because those choose the saved layout. A stale client cannot authorize server mutations.
The legacy UI groups Composer/Flow/Missions and requires all three opt-ins.

Mission domain admission, resume, intervention, dispatch, scheduling and
worker startup enforce the same policy, including terminal WebSocket
promotion. Turning Missions off closes admission first, then asks active
workers to stop and persists them as paused. A partial pause is returned as an
error and remains visibly held; turning Missions on asks before recovering
active runs and starting pending schedules. Recovery and scheduling do not
start automatically when disabled. Creating the durable run record is
serialized with feature-setting changes, and resuming an existing run holds
the same boundary through worker registration. Recovery and intervention
resumes use that boundary too. A disable either wins before a start/resume
boundary, or waits for it and then includes the run in the pause pass.
HTTP-triggered pauses outlive a disconnected settings request so the saved-off
state is followed by the complete pause attempt.
Manual diagnostic steps also register at admission, allow only one active step
per run, and are cancelled and joined with the worker before pause or cancel is
reported complete. A per-run pause barrier prevents a new step from entering
during that transition. Blocked runs are included if an independent manual step
is active. If runtime termination cannot be confirmed, the operation returns an
error and does not persist a successful pause.
The CLI provider invocation and ordinary terminal session remain available.
Existing authorized historical reads, pause/cancel of legacy runs, schedule
cancellation, usage import, and Release Desk read-model contracts are retained.
Pausing a run requests cancellation and waits for its current provider or
verification step to acknowledge it. It cannot forcibly stop an external
provider process that ignores cancellation or a separately owned Maestro run;
those still require their existing control paths.

## Validation and governance

Test the default ON profile and the everything-OFF profile independently. No
bypass of auth, CSRF, control ownership or entitlement.

The existing 48-capability acceptance matrix remains preserved as the previous
full-feature certification contract; its verifier still requires exact-SHA
evidence. Do not mark a capability verified merely because its UI is hidden.
Before publication, version a session-first release certification profile
with core gates mandatory and separately exercise optional modules with
explicit flags ON and OFF. Keep previous evidence and the exact-SHA security,
platform, device and terminal gates. Until the profile and its verifier are
implemented and approved, release status remains NO_GO.

Known limits: low-level internal runner fixtures are not an independent
public execution API. Historical read projections may continue to expose
stored records to authorized callers. All optional entrypoints and dedicated
end-to-end suites must be re-audited at the final SHA.

## Session-first profile inventory (planning)

The versioned `docs/reference/agent-workspace-v1-profiles.json` separates the 39
core capabilities and 9 explicitly gated capabilities while retaining all 48
historic requirements. Unclassified capabilities remain mandatory, including
security, recovery, terminal, cross-platform and two-device evidence.
Run `node scripts/verify-agent-workspace-profiles.mjs` to detect scope drift.
This is not a publication authorization. The signed evidence verifier still
requires 48 capabilities until a profile-bound signed schema and producer
are implemented and the owner approves the new gate.

The layout envelope stores independent core and full profiles; switching flags
preserves the inactive profile, including tabs and splits. Editing one profile
does not overwrite the other profile. Older clients and named snapshot
restoration must be tested before claiming cross-version preservation.

Synthetic documentation screenshots for optional modules use explicit opt-in
in isolated fixture servers, not production defaults. Screenshots must be
regenerated by the existing capture workflow; do not edit the manifest SHA
manually to bypass visual verification.
