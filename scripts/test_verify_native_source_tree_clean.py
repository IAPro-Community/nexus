"""Tests for the native HUD exact-source preflight."""
import pathlib
import subprocess
import sys
import tempfile
import unittest


ROOT = pathlib.Path(__file__).resolve().parent
HELPER = ROOT / "verify-native-source-tree-clean.py"


class NativeSourceTreeCleanTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.repo = pathlib.Path(self.tmp.name) / "repo"
        self.repo.mkdir()
        self.git("init", "-q")
        self.git("config", "user.name", "Native Guard Test")
        self.git("config", "user.email", "native-guard@example.invalid")
        (self.repo / "source.go").write_text("package source\n", encoding="utf-8")
        self.git("add", "source.go")
        self.git("commit", "-qm", "baseline")
        self.evidence = self.repo / "evidence" / "linux-x11"

    def git(self, *args):
        return subprocess.run(
            ["git", "-C", str(self.repo), *args],
            check=True,
            capture_output=True,
            text=True,
        )

    def verify(self, evidence=None):
        return subprocess.run(
            [
                sys.executable,
                str(HELPER),
                "--repo",
                str(self.repo),
                "--evidence-dir",
                str(evidence or self.evidence),
            ],
            capture_output=True,
            text=True,
            check=False,
        )

    def test_clean_checkout_passes(self):
        self.assertEqual(self.verify().returncode, 0)

    def test_unstaged_tracked_change_blocks(self):
        (self.repo / "source.go").write_text("package changed\n", encoding="utf-8")
        result = self.verify()
        self.assertEqual(result.returncode, 1)
        self.assertIn("source.go", result.stderr)

    def test_staged_tracked_change_blocks(self):
        (self.repo / "source.go").write_text("package changed\n", encoding="utf-8")
        self.git("add", "source.go")
        result = self.verify()
        self.assertEqual(result.returncode, 1)
        self.assertIn("source.go", result.stderr)

    def test_untracked_source_outside_evidence_blocks(self):
        (self.repo / "extra.go").write_text("package source\n", encoding="utf-8")
        result = self.verify()
        self.assertEqual(result.returncode, 1)
        self.assertIn("extra.go", result.stderr)

    def test_untracked_evidence_is_allowed(self):
        self.evidence.mkdir(parents=True)
        (self.evidence / "HUD_NATIVE_RESULTS.json").write_text("{}\n", encoding="utf-8")
        self.assertEqual(self.verify().returncode, 0)

    def test_tracked_source_directory_cannot_exempt_untracked_source(self):
        scripts = self.repo / "scripts"
        scripts.mkdir()
        (scripts / "tracked.py").write_text("pass\n", encoding="utf-8")
        self.git("add", "scripts/tracked.py")
        self.git("commit", "-qm", "tracked script")
        (scripts / "untracked.go").write_text("package source\n", encoding="utf-8")
        result = self.verify(scripts)
        self.assertEqual(result.returncode, 1)
        self.assertIn("scripts/untracked.go", result.stderr)

    def test_repository_root_cannot_be_used_as_evidence_exemption(self):
        (self.repo / "extra.go").write_text("package source\n", encoding="utf-8")
        result = self.verify(self.repo)
        self.assertEqual(result.returncode, 1)
        self.assertIn("extra.go", result.stderr)


if __name__ == "__main__":
    unittest.main()
