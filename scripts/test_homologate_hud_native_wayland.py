"""Pure fail-closed contract tests for the Linux Wayland probe runner."""
import importlib.util
import contextlib
import io
import pathlib
import signal
import struct
import tempfile
import unittest
from unittest import mock
import zlib


ROOT = pathlib.Path(__file__).resolve().parent
SCRIPT = ROOT / "homologate-hud-native-wayland.py"
SPEC = importlib.util.spec_from_file_location("native_wayland_probe", SCRIPT)
assert SPEC is not None and SPEC.loader is not None
PROBE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(PROBE)


def png_header(width=128, height=96):
    data = struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)
    crc = zlib.crc32(b"IHDR" + data) & 0xFFFFFFFF
    return b"\x89PNG\r\n\x1a\n" + struct.pack(">I", len(data)) + b"IHDR" + data + struct.pack(">I", crc)


class WaylandProbeContractTests(unittest.TestCase):
    def test_report_never_claims_manual_reviews_or_build_attestation(self):
        report = PROBE.report_template("a" * 40, 20, "b" * 64)
        self.assertEqual(report["platform"], "linux-wayland")
        self.assertEqual(report["verdict"], "BLOCKED")
        self.assertEqual(report["visual_shadow_review"], "NOT_TESTED")
        self.assertEqual(report["transparent_click_through"], "NOT_TESTED")
        self.assertNotIn("build_attestation", report)

    def test_args_require_explicit_full_sha_and_bound_cycles(self):
        with tempfile.TemporaryDirectory() as temp:
            args = PROBE.parse_args(["hud", temp, "--sha", "a" * 40])
            self.assertEqual(args.cycles, 20)
            self.assertEqual(args.sha, "a" * 40)
            with self.assertRaises(SystemExit):
                PROBE.parse_args(["hud", temp, "--sha", "short"])
            with self.assertRaises(SystemExit):
                PROBE.parse_args(["hud", temp, "--sha", "a" * 40, "--cycles", "51"])

    def test_internal_child_entry_point_is_blocked_for_direct_invocations(self):
        with tempfile.TemporaryDirectory() as temp:
            with (
                mock.patch.dict(PROBE.os.environ, {}, clear=True),
                mock.patch.object(PROBE, "_inside_main") as inside_main,
                contextlib.redirect_stdout(io.StringIO()) as output,
            ):
                self.assertEqual(PROBE.main(["--inside", str(pathlib.Path(temp) / "context.json")]), 1)
            inside_main.assert_not_called()
            self.assertIn("internal child entry point", output.getvalue())

    def test_session_result_ignores_desktop_service_output(self):
        stdout = (
            "SpiRegistry daemon is running with well-known name\n"
            + PROBE.SESSION_RESULT_PREFIX
            + '{"verdict":"BLOCKED","reason":"calibration"}\n'
            + "gnome-shell-calendar-server: exiting\n"
        )
        self.assertEqual(
            PROBE.parse_session_result(stdout),
            {"verdict": "BLOCKED", "reason": "calibration"},
        )

    def test_session_result_rejects_missing_and_duplicate_markers(self):
        with self.assertRaises(PROBE.ProbeBlocked):
            PROBE.parse_session_result("desktop service output\n")
        result = PROBE.SESSION_RESULT_PREFIX + '{"verdict":"BLOCKED"}'
        with self.assertRaises(PROBE.ProbeBlocked):
            PROBE.parse_session_result(result + "\n" + result)

    def test_png_header_requires_signature_ihdr_crc_and_bounds(self):
        with tempfile.TemporaryDirectory() as temp:
            path = pathlib.Path(temp) / "good.png"
            path.write_bytes(png_header())
            self.assertTrue(PROBE.valid_png(path))
            path.write_bytes(b"x" * 400)
            self.assertFalse(PROBE.valid_png(path))
            path.write_bytes(png_header(width=20))
            self.assertFalse(PROBE.valid_png(path))

    def test_window_geometry_requires_integer_dimensions(self):
        self.assertEqual(
            PROBE._rect({"frame": {"x": 1, "y": 2, "width": 160, "height": 160}}),
            (1, 2, 160, 160),
        )
        with self.assertRaises(PROBE.ProbeBlocked):
            PROBE._rect({"frame": {"x": 1, "y": 2, "width": "160", "height": 160}})

    def test_detached_popup_counts_closed_only_when_original_capsule_is_alone(self):
        capsule = {
            "appId": "com.iapro.nexus.hud",
            "frame": {"x": 20, "y": 30, "width": 160, "height": 160},
        }
        popup = {
            "appId": "com.iapro.nexus.hud",
            "frame": {"x": 200, "y": 100, "width": 420, "height": 360},
        }
        self.assertIsNone(PROBE._detached_popup_closed([capsule, popup], capsule, capsule["appId"]))
        self.assertIs(PROBE._detached_popup_closed([capsule], capsule, capsule["appId"]), capsule)
        moved_capsule = {**capsule, "frame": {"x": 21, "y": 30, "width": 160, "height": 160}}
        self.assertIsNone(PROBE._detached_popup_closed([moved_capsule], capsule, capsule["appId"]))
        wrong_app = {**capsule, "appId": "unexpected.app"}
        self.assertIsNone(PROBE._detached_popup_closed([wrong_app], capsule, capsule["appId"]))

    def test_probe_children_inherit_outer_dbus_process_group(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            child = object()
            with mock.patch.object(PROBE.subprocess, "Popen", return_value=child) as popen:
                PROBE._proc_start(["hud"], {}, root / "out.log", root / "err.log")
            self.assertNotIn("start_new_session", popen.call_args.kwargs)

    def test_group_cleanup_escalates_from_term_to_kill(self):
        calls = []

        def killpg(pgid, sig):
            calls.append((pgid, sig))
            if sig == 0:
                raise ProcessLookupError

        with mock.patch.object(PROBE.os, "killpg", side_effect=killpg):
            self.assertTrue(PROBE._terminate_process_group(7812, grace_seconds=0))
        self.assertEqual(calls, [(7812, signal.SIGTERM), (7812, signal.SIGKILL), (7812, 0)])

    def test_outer_session_owns_and_kills_group_on_timeout(self):
        class TimedOutSession:
            pid = 4312
            returncode = None

            def communicate(self, timeout):
                raise PROBE.subprocess.TimeoutExpired("dbus-run-session", timeout)

            def wait(self, timeout):
                return 0

        with tempfile.TemporaryDirectory() as temp:
            private = pathlib.Path(temp)

            def group_has_exited(pgid, sig):
                self.assertEqual(pgid, 4312)
                self.assertEqual(sig, signal.SIGTERM)
                raise ProcessLookupError

            with (
                mock.patch.object(PROBE.subprocess, "Popen", return_value=TimedOutSession()) as popen,
                mock.patch.object(PROBE.os, "killpg", side_effect=group_has_exited) as killpg,
            ):
                with self.assertRaises(PROBE.ProbeBlocked):
                    PROBE._run_session(pathlib.Path("/repo"), pathlib.Path("/hud"), 20, private)
            self.assertTrue(popen.call_args.kwargs["start_new_session"])
            self.assertEqual(popen.call_args.kwargs["env"][PROBE.INTERNAL_PROBE_ENV], "1")
            self.assertGreaterEqual(killpg.call_count, 3)
            self.assertTrue(all(call.args == (4312, signal.SIGTERM) for call in killpg.call_args_list))

    def test_normal_child_cleanup_terminates_direct_process(self):
        child = mock.Mock()
        child.poll.return_value = None
        child.wait.return_value = 0
        PROBE._stop_process(child)
        child.terminate.assert_called_once_with()
        child.wait.assert_called_once_with(timeout=5)
        child.kill.assert_not_called()

    def test_child_cleanup_kills_and_reaps_unresponsive_direct_child(self):
        child = mock.Mock()
        child.poll.return_value = None
        child.wait.side_effect = [PROBE.subprocess.TimeoutExpired("child", 5), 0]
        PROBE._stop_process(child)
        child.terminate.assert_called_once_with()
        child.kill.assert_called_once_with()
        self.assertEqual(child.wait.call_count, 2)

    def test_evidence_directory_rejects_symlink_before_following_it(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            target = root / "target"
            target.mkdir(mode=0o700)
            link = root / "evidence-link"
            link.symlink_to(target, target_is_directory=True)
            with self.assertRaises(PROBE.ProbeBlocked):
                PROBE._prepare_evidence_directory(link)

    def test_report_write_does_not_replace_destination_created_before_link(self):
        with tempfile.TemporaryDirectory() as temp:
            out = pathlib.Path(temp)
            destination = out / "HUD_NATIVE_RESULTS.json"
            destination.write_text("existing evidence\n", encoding="utf-8")
            with self.assertRaises(PROBE.ProbeBlocked):
                PROBE._write_report(out, {"verdict": "BLOCKED"})
            self.assertEqual(destination.read_text(encoding="utf-8"), "existing evidence\n")
            self.assertFalse((out / ".HUD_NATIVE_RESULTS.json.tmp").exists())

    def test_private_cleanup_mount_failure_sets_report_blocked(self):
        report = {"verdict": "PASS_FUNCTIONAL_PENDING_VISUAL", "reason": "cycles completed"}
        private = pathlib.Path("/tmp/private-profile")
        with mock.patch.object(PROBE, "_remove_private", side_effect=PROBE.ProbeBlocked("mount remains")):
            PROBE._cleanup_private(private, report)
        self.assertEqual(report["verdict"], "BLOCKED")
        self.assertIn("mount remains", report["reason"])

    def test_private_cleanup_wait_timeout_raises_instead_of_returning_success(self):
        with tempfile.TemporaryDirectory() as temp:
            private = pathlib.Path(temp) / "profile"
            private.mkdir()
            result = PROBE.subprocess.CompletedProcess(
                args=["findmnt"], returncode=0, stdout=f"{private / 'run'}\n", stderr=""
            )
            with (
                mock.patch.object(PROBE.shutil, "which", return_value="/usr/bin/findmnt"),
                mock.patch.object(PROBE.subprocess, "run", return_value=result),
                mock.patch.object(PROBE.time, "sleep"),
            ):
                with self.assertRaises(PROBE.ProbeBlocked):
                    PROBE._remove_private(private)
            self.assertTrue(private.is_dir())


if __name__ == "__main__":
    unittest.main()
