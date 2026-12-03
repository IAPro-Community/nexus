# Verify public diagnostics contain test names only, with synthetic secrets.
$ErrorActionPreference = 'Stop'
# The certification script runs under StrictMode, so the summary helpers must
# not rely on scalar properties that only exist on collections.
Set-StrictMode -Version Latest
. (Join-Path $PSScriptRoot 'windows-first-run-failure-summary.ps1')

$raw = @'
C:\Users\alice\secret-project\source.go
NEXUS_SESSION_TOKEN=SECRET_TOKEN_WOULD_LEAK
--- FAIL: TestOutputFlushOnClose (0.04s)
--- FAIL: TestHostWriterHandoff (0.20s)
--- FAIL: TestHostWriterHandoff (0.20s)
FAIL github.com/IAPro-Community/nexus/internal/control/terminal
'@
$summary = Get-NexusGoFailureSummary -RawDiagnostics $raw
$expected = 'Go test failures: TestHostWriterHandoff, TestOutputFlushOnClose; see private log'
if ($summary -ne $expected) { throw 'Sanitizer did not emit stable test identifiers' }
if ($summary -match 'alice|secret|TOKEN|source\.go|Users') {
    throw 'Sanitizer emitted confidential test output'
}
if ((Get-NexusGoFailureSummary -RawDiagnostics 'panic: test timed out after 10m0s') -ne 'Go test timed out; see private log') {
    throw 'Sanitizer did not recognize timeouts'
}
if ((Get-NexusGoFailureSummary -RawDiagnostics 'FAIL') -ne 'Go test failed; see private log') {
    throw 'Sanitizer did not fail closed'
}
Write-Host '[PASS] Sanitized ConPTY diagnostics expose only test identifiers.'

$webRaw = @'
FAIL src/features/projects/gitWorktrees.test.ts > example
FAIL src/secret/TOKEN.test.ts
test at scripts/e2e-platform.node-test.mjs:12:1
C:\Users\alice\secret-project
NEXUS_SESSION_TOKEN=SECRET_TOKEN_WOULD_LEAK
'@
$webSummary = Get-NexusWebFailureSummary -RawDiagnostics $webRaw -AllowedTests @(
    'src/features/projects/gitWorktrees.test.ts', 'scripts/e2e-platform.node-test.mjs'
)
if ($webSummary -ne 'Web test failures: scripts/e2e-platform.node-test.mjs, src/features/projects/gitWorktrees.test.ts; see private log') {
    throw 'Web sanitizer did not report only allowlisted test paths'
}
if ($webSummary -match 'alice|secret|TOKEN|Users|example') {
    throw 'Web sanitizer emitted confidential test output'
}
if ((Get-NexusWebFailureSummary -RawDiagnostics $webRaw) -ne 'Web tests failed; see private log') {
    throw 'Web sanitizer did not fail closed'
}
Write-Host '[PASS] Sanitized Web diagnostics expose only allowlisted test paths.'

# node --test reports failures in TAP, so the vitest-only extraction cannot see
# them. The failing case must still be identifiable in the public summary.
$tapRaw = @'
# Subtest: scripts/process-termination.node-test.mjs
not ok 1 - terminateProcess waits until the child has actually exited
  ---
  duration_ms: 12.6
# fail 1
'@
$tapSummary = Get-NexusWebFailureSummary -RawDiagnostics $tapRaw
$expectedTap = 'Web test failures: terminateProcess waits until the child has actually exited; see private log'
if ($tapSummary -ne $expectedTap) {
    throw "Web sanitizer did not report the TAP failure: $tapSummary"
}
Write-Host '[PASS] Sanitized Web diagnostics expose node --test TAP failures.'

# A dynamic TAP title that carries environment data must never be surfaced.
$tapSecretRaw = @'
not ok 1 - session token SECRET_TOKEN_WOULD_LEAK for C:\Users\alice
'@
$tapSecretSummary = Get-NexusWebFailureSummary -RawDiagnostics $tapSecretRaw
if ($tapSecretSummary -ne 'Web tests failed; see private log') {
    throw "Web sanitizer leaked a dynamic TAP title: $tapSecretSummary"
}
Write-Host '[PASS] Sanitized Web diagnostics never leak dynamic TAP titles.'

$loadRaw = @'
Failed to load ./src/features/projects/gitWorktrees.test.ts
'@
$loadSummary = Get-NexusWebFailureSummary -RawDiagnostics $loadRaw -AllowedTests @(
    'src/features/projects/gitWorktrees.test.ts'
)
if ($loadSummary -ne 'Web test load failures: src/features/projects/gitWorktrees.test.ts; see private log') {
    throw "Web sanitizer did not report the load failure: $loadSummary"
}
Write-Host '[PASS] Sanitized Web diagnostics expose uncollectable suites.'

if ((Get-NexusWebFailureSummary -RawDiagnostics ' Tests  3 failed | 1109 passed') -ne 'Web test failures: 3 failed test(s); see private log') {
    throw 'Web sanitizer did not report the vitest failure count'
}
$unhandledRaw = @'
Vitest caught 1 unhandled error during the test run.
Unhandled Error: Cannot log after tests are done. Did you forget to wait for something async in your test?
  ❯ src/api.test.ts:12:5
      TypeError: Cannot read properties of undefined
'@
$unhandledSummary = Get-NexusWebFailureSummary -RawDiagnostics $unhandledRaw -AllowedTests @(
    'src/features/projects/projectPruneModel.test.ts', 'src/api.test.ts'
)
$expectedUnhandled = 'Web test runner reported an unhandled error (Error, TypeError) [post-test logging] in src/api.test.ts at src/api.test.ts:12:5; see private log'
if ($unhandledSummary -ne $expectedUnhandled) {
    throw "Web sanitizer did not report the unhandled error source: $unhandledSummary"
}
if ($unhandledSummary -match 'Cannot log|Cannot read|properties of undefined') {
    throw 'Web sanitizer leaked the unhandled error message'
}
# A reported failing test stays the primary signal even if an unhandled error
# was captured afterwards.
if ((Get-NexusWebFailureSummary -RawDiagnostics ("FAIL src/api.test.ts > example`n" + $unhandledRaw) -AllowedTests @('src/api.test.ts')) -ne 'Web test failures: src/api.test.ts; see private log') {
    throw 'Web sanitizer did not keep the failing test as the primary signal'
}
# The stack of an unhandled error points at the source under test, so the
# position must be reported for tracked source files as well.
$stackRaw = @'
Unhandled Error: TypeError
    at refreshGlobal (D:\a\nexus\web\src\app\useNexusData.ts:245:20)
'@
$stackSummary = Get-NexusWebFailureSummary -RawDiagnostics $stackRaw -AllowedTests @(
    'src/app/useNexusData.ts'
)
if ($stackSummary -notmatch 'at src/app/useNexusData\.ts:245:20') {
    throw "Web sanitizer did not report the source position: $stackSummary"
}
if ($stackSummary -match 'D:\\a\\nexus') {
    throw 'Web sanitizer leaked the absolute build path'
}
if ((Get-NexusWebFailureSummary -RawDiagnostics 'Unhandled Error: boom') -ne 'Web test runner reported an unhandled error (Error); see private log') {
    throw 'Web sanitizer did not recognize unhandled errors'
}
Write-Host '[PASS] Sanitized Web diagnostics expose vitest counts and unhandled errors.'
