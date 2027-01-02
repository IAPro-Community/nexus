"""Regression tests for fail-closed native HUD cross-platform certification."""
import datetime as dt
import json
import pathlib
import subprocess
import sys
import struct
import zlib
import tempfile
import unittest


ROOT = pathlib.Path(__file__).resolve().parent
AGGREGATOR = ROOT / "verify-hud-native-evidence.py"
SHA = "a" * 40
BIN_HASH = "b" * 64


def make_png() -> bytes:
    """Generate a minimal valid 128x96 RGB PNG, not a forged PNG signature."""
    def chunk(name: bytes, payload: bytes) -> bytes:
        return (
            struct.pack(">I", len(payload)) + name + payload +
            struct.pack(">I", zlib.crc32(name + payload) & 0xFFFFFFFF)
        )
    width, height = 128, 96
    # A deterministic non-uniform frame keeps the PNG realistic enough to
    # exceed the screenshot size floor in the verifier.
    rows = b"".join(
        b"\x00" + bytes(((x * 37 + y * 19 + (x * y) % 251) & 255)
                        for x in range(width * 3))
        for y in range(height)
    )
    header = struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)
    return (
        b"\x89PNG\r\n\x1a\n" +
        chunk(b"IHDR", header) + chunk(b"IDAT", zlib.compress(rows)) +
        chunk(b"IEND", b"")
    )


class HUDNativeEvidenceTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = pathlib.Path(self.tmp.name)
        self.platforms = {
            p: self.root / p
            for p in ("windows", "linux-x11", "linux-wayland", "darwin")
        }
        for path in self.platforms.values():
            path.mkdir(parents=True)

    def create_report(self, platform, *, review=False, sha=SHA, cycles=20):
        folder = self.platforms[platform]
        data = {
            "sha": sha,
            "platform": platform,
            "verdict": "PASS_FUNCTIONAL_PENDING_VISUAL",
            "cycles_requested": 20,
            "cycles_completed": cycles,
            "binary_sha256": BIN_HASH,
            "visual_shadow_review": "PASS" if review else "NOT_TESTED",
            "transparent_click_through": "PASS" if review else "NOT_TESTED",
        }
        if platform == "linux-wayland":
            data["click_through_receipt"] = "PASS_FUNCTIONAL_PENDING_VISUAL"
            data["click_through_points"] = [{"x": 4, "y": 4, "receipt_count": 2}]
        if review:
            data["review"] = {
                "reviewer": "native-platform-reviewer",
                "reviewed_at_utc": dt.datetime.now(dt.timezone.utc).isoformat(),
            }
            data["build_attestation"] = {"source_sha": sha, "binary_sha256": BIN_HASH}
        (folder / "HUD_NATIVE_RESULTS.json").write_text(json.dumps(data), encoding="utf-8")
        for name in ("HUD_BEFORE.png", "HUD_EXPANDED.png"):
            (folder / name).write_bytes(make_png())

    def verify(self):
        args = [
            sys.executable, str(AGGREGATOR),
            "--sha", SHA,
            "--windows", str(self.platforms["windows"]),
            "--linux-x11", str(self.platforms["linux-x11"]),
            "--linux-wayland", str(self.platforms["linux-wayland"]),
            "--darwin", str(self.platforms["darwin"]),
            "--output", str(self.root / "summary.json"),
        ]
        proc = subprocess.run(args, capture_output=True, text=True, check=False)
        return proc, json.loads((self.root / "summary.json").read_text(encoding="utf-8"))

    def test_missing_platforms_remain_inconclusive(self):
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "INCONCLUSIVE")

    def test_missing_wayland_blocks_otherwise_complete_matrix(self):
        for platform in ("windows", "linux-x11", "darwin"):
            self.create_report(platform, review=True)
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "INCONCLUSIVE")
        self.assertEqual(report["platforms"][2]["platform"], "linux-wayland")
        self.assertIn(
            "missing HUD_NATIVE_RESULTS.json",
            report["platforms"][2]["issues"],
        )

    def test_click_success_cannot_automatically_claim_visual_parity(self):
        for platform in self.platforms:
            self.create_report(platform)
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "INCONCLUSIVE")
        self.assertTrue(any("manual native review" in issue
                            for item in report["platforms"] for issue in item["issues"]))

    def test_mismatched_sha_blocks_certification(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        self.create_report("darwin", review=True, sha="c" * 40)
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "INCONCLUSIVE")
        self.assertIn("source SHA mismatch", report["platforms"][3]["issues"])

    def test_all_approved_same_sha_evidence_is_go(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 0)
        self.assertEqual(report["verdict"], "GO")

    def test_wayland_receipt_is_required_for_go(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        path = self.platforms["linux-wayland"] / "HUD_NATIVE_RESULTS.json"
        data = json.loads(path.read_text(encoding="utf-8"))
        data.pop("click_through_receipt")
        path.write_text(json.dumps(data), encoding="utf-8")
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "INCONCLUSIVE")
        self.assertIn(
            "Wayland background click-through receipt missing/invalid",
            report["platforms"][2]["issues"],
        )

    def test_failed_wayland_receipt_is_no_go(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        path = self.platforms["linux-wayland"] / "HUD_NATIVE_RESULTS.json"
        data = json.loads(path.read_text(encoding="utf-8"))
        data["click_through_receipt"] = "FAIL"
        path.write_text(json.dumps(data), encoding="utf-8")
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "NO_GO")
        self.assertIn(
            "Wayland background click-through receipt failed",
            report["platforms"][2]["issues"],
        )

    def test_corrupt_screenshot_cannot_be_certified(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        (self.platforms["windows"] / "HUD_EXPANDED.png").write_bytes(b"x" * 900)
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "INCONCLUSIVE")
        self.assertIn("invalid PNG screenshot: HUD_EXPANDED.png", report["platforms"][0]["issues"])

    def test_confirmed_native_shadow_failure_is_no_go(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        path = self.platforms["darwin"] / "HUD_NATIVE_RESULTS.json"
        data = json.loads(path.read_text())
        data["visual_shadow_review"] = "FAIL"
        path.write_text(json.dumps(data))
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "NO_GO")

    def test_confirmed_transparent_input_failure_is_no_go(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        path = self.platforms["windows"] / "HUD_NATIVE_RESULTS.json"
        data = json.loads(path.read_text())
        data["transparent_click_through"] = "FAIL"
        path.write_text(json.dumps(data))
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "NO_GO")

    def test_failed_native_mouse_test_is_no_go(self):
        for platform in self.platforms:
            self.create_report(platform, review=True)
        file = self.platforms["windows"] / "HUD_NATIVE_RESULTS.json"
        data = json.loads(file.read_text())
        data["verdict"] = "NO_GO"
        file.write_text(json.dumps(data))
        proc, report = self.verify()
        self.assertEqual(proc.returncode, 1)
        self.assertEqual(report["verdict"], "NO_GO")


if __name__ == "__main__":
    unittest.main()
