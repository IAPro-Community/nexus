package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// Opt in with NEXUS_MAESTRO_V1_TEST_ROOT pointing at a trusted Maestro v1
// package. The project, HOME and receipts are always fresh test directories.
// Only fixture admission and verification use Node directly. All observations
// and the cancellation go through the production Nexus handlers and Bridge.
func TestNexMaestroLiveReadAndCancelPendingSubmission(t *testing.T) {
	root := os.Getenv("NEXUS_MAESTRO_V1_TEST_ROOT")
	if root == "" {
		t.Skip("set NEXUS_MAESTRO_V1_TEST_ROOT to a trusted Maestro v1 package")
	}
	if runtime.GOOS == "windows" {
		t.Skip("isolated CLI launcher requires POSIX sh and env -i")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("Maestro runtime root must be absolute")
	}
	node, err := exec.LookPath("node")
	if err != nil || !filepath.IsAbs(node) {
		t.Fatal("a local Node executable is required")
	}
	f := newNexMaestroFixture(t)
	f.bridge = canonicalNexMaestro()
	workspace := f.project.CanonicalPath
	if entries, err := os.ReadDir(workspace); err != nil || len(entries) != 0 {
		t.Fatal("expected the isolated fixture project to be empty")
	}
	home := t.TempDir()
	launcher := filepath.Join(t.TempDir(), "maestro")
	// Reject any new flags (especially --with-worker), project or subcommand.
	// The Bridge receives an empty executable search path and no account env.
	if err := os.WriteFile(launcher, []byte(`#!/bin/sh
set -eu
[ "$#" -eq 4 ] && [ "$1" = bridge ] && [ "$2" = --stdio ] && [ "$3" = --project-path ] && [ "$4" = "$TEST_WORKSPACE" ] || exit 64
cd "$TEST_WORKSPACE"
exec /usr/bin/env -i HOME="$TEST_HOME" TMPDIR="$TEST_HOME" PATH="$TEST_HOME" ORQUESTRADOR_MAESTRO_BRIDGE_MEMORY_WRITE=0 "$TEST_NODE" "$TEST_CLI" "$@"
`), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_WORKSPACE", workspace)
	t.Setenv("TEST_HOME", home)
	t.Setenv("TEST_NODE", node)
	t.Setenv("TEST_CLI", filepath.Join(root, "bin", "orquestrador-maestro.js"))
	t.Setenv("NEXUS_MAESTRO_BIN", launcher)
	t.Setenv("PATH", home)

	// Use Maestro's own durable admission fixture contract. There is no
	// executable manifest, account, worker or runs.submit call.
	checkStore := func(expectedID, status string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, node, "-e", `
const assert = require("node:assert/strict");
const path = require("node:path");
const hash = value => require("node:crypto").createHash("sha256").update(value).digest("hex");
const [root, expected, status] = process.argv.slice(1);
const pkg = require(path.join(root, "package.json"));
assert.equal(pkg.name, "@iapro/orquestrador-maestro-cli");
assert.match(pkg.version, /^1\./);
const { MaestroApplication } = require(path.join(root, "runtime/application"));
(async () => {
  const projectRoot = process.cwd();
  const { store } = new MaestroApplication({ projectRoot });
  assert.equal(store.filePath, path.join(projectRoot, ".orquestrador", "runtime", "runs.json"));
  if (!expected) {
    assert.equal((await store.listProjects()).length, 0);
    assert.equal((await store.listRunSubmissions()).length, 0);
    const projectId = "project-nex-fixture";
    await store.createProject({id: projectId, path: projectRoot});
    await store.admitRunSubmission({
      projectId, clientKey: "nex-test-client", taskCount: 1, providers: ["opencode"],
      planDigest: hash("plan"), artifactDigest: hash("artifact"),
      approvalDigest: hash("fixture"), workspaceFingerprint: hash(projectRoot),
      maxAttempts: 1, maxDurationMs: 10000, maxCostUSD: 0
    });
  }
  const rows = await store.listRunSubmissions();
  assert.equal(rows.length, 1);
  const [row] = rows;
  if (expected) assert.equal(row.id, expected);
  assert.equal(row.status, status);
  assert.equal(row.maxCostUSD, 0);
  assert.equal(row.fence, 0);
  assert.equal(row.workerId, null);
  assert.equal(row.runId, null);
  assert.equal((await store.listRuns()).length, 0);
  assert.equal((await store.listExecutions()).length, 0);
  process.stdout.write(row.id);
})().catch(error => { console.error(error); process.exitCode = 1; });
`, root, expectedID, status)
		cmd.Dir = workspace
		cmd.Env = []string{"HOME=" + home, "TMPDIR=" + home, "PATH=" + home}
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated Maestro RunStore: %v %s", err, output)
		}
		id := strings.TrimSpace(string(output))
		if !nexSubmissionID.MatchString(id) {
			t.Fatal("missing canonical fixture submission ID")
		}
		return id
	}
	id := checkStore("", "PENDING_WORKER")
	assertSnapshot := func(status string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+f.project.ID+"/maestro/submissions?limit=100&offset=0", nil)
		req.Header.Set("Authorization", "Bearer "+f.session.ID)
		w := httptest.NewRecorder()
		f.h.handleProjectMaestroSubmissions(w, req)
		var page handoff.MaestroSubmissionSnapshot
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &page) != nil ||
			page.ProjectID != "project-nex-fixture" || page.Total != 1 || len(page.Submissions) != 1 ||
			page.Submissions[0].SubmissionID != id || page.Submissions[0].Status != status {
			t.Fatalf("expected the single fixture submission in %s, HTTP %d", status, w.Code)
		}
	}
	propose := func(action string) string {
		t.Helper()
		body := fmt.Sprintf(`{"action_id":%q,"params":{"project_id":%q,"submission_id":%q}}`, action, f.project.ID, id)
		r := f.post(t, "propose", body, http.StatusCreated)
		if r.Status != nexus.NexActionStatusProposed || r.Params["submission_id"] != id ||
			r.Params["status"] != "PENDING_WORKER" || r.Params["revision"] == "" {
			t.Fatal("proposal did not bind the pending fixture submission")
		}
		return r.ReceiptID
	}
	assertSnapshot("PENDING_WORKER")
	read := propose(nexus.NexReadMaestroSubmission)
	observed := f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true}`, read), http.StatusOK)
	if observed.Status != nexus.NexActionStatusExecuted || observed.Summary != "Maestro submission: PENDING_WORKER" {
		t.Fatal("read did not confirm the live pending status")
	}
	receipt := propose(nexus.NexCancelMaestroSubmission)
	f.post(t, "confirm", fmt.Sprintf(`{"receipt_id":%q,"approved":true}`, receipt), http.StatusForbidden)
	assertSnapshot("PENDING_WORKER")
	decision := fmt.Sprintf(`{"receipt_id":%q,"approved":true,"confirm_submission_id":%q}`, receipt, id)
	if canceled := f.post(t, "confirm", decision, http.StatusOK); canceled.Status != nexus.NexActionStatusExecuted {
		t.Fatalf("cancellation was not confirmed: %s", canceled.Status)
	}
	const confirmed = "CANCELLED" //nolint:misspell // Canonical Maestro Bridge status.
	assertSnapshot(confirmed)
	checkStore(id, confirmed)
	t.Log("Maestro v1 verified one pending submission, rejected missing target, confirmed cancellation, zero claims, runs and executions")
}
