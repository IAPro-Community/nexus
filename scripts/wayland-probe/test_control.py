import argparse
import pathlib
import shutil
import subprocess
import unittest
import ast

from control import request_for

ROOT = pathlib.Path(__file__).resolve().parent


class WaylandProbeRequestTests(unittest.TestCase):
    def test_capture_request_accepts_plain_png_name(self):
        args = argparse.Namespace(
            op="capture",
            x=10,
            y=20,
            width=500,
            height=300,
            name="HUD_BEFORE.png",
        )
        request = request_for(args, "test-id")
        self.assertEqual(request["op"], "capture")
        self.assertEqual(request["name"], "HUD_BEFORE.png")

    def test_capture_request_rejects_paths(self):
        for name in ("../escape.png", r"..\escape.png", "/tmp/escape.png"):
            args = argparse.Namespace(
                op="capture",
                x=0,
                y=0,
                width=300,
                height=200,
                name=name,
            )
            with self.subTest(name=name), self.assertRaises(ValueError):
                request_for(args, "test-id")

    def test_click_request_contains_only_coordinates_and_id(self):
        args = argparse.Namespace(op="click", x=100.5, y=200.25)
        self.assertEqual(
            request_for(args, "test-id"),
            {"id": "test-id", "op": "click", "x": 100.5, "y": 200.25},
        )

    def test_extension_is_valid_module_syntax(self):
        node = shutil.which("node")
        if node is None:
            self.skipTest("Node.js is required for static GJS module syntax validation")
        extension = ROOT / "extension.js"
        result = subprocess.run(
            [node, "--input-type=module", "--check"],
            input=extension.read_text(encoding="utf-8"),
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_prototype_does_not_write_release_evidence(self):
        extension_source = (ROOT / "extension.js").read_text(encoding="utf-8")
        controller_source = (ROOT / "control.py").read_text(encoding="utf-8")
        for source in (extension_source, controller_source):
            self.assertNotIn("HUD_NATIVE_RESULTS.json", source)
            self.assertNotIn("PASS_FUNCTIONAL_PENDING_VISUAL", source)

    def test_driver_and_receipt_client_are_valid_python(self):
        for name in ("control.py", "click_target.py"):
            with self.subTest(name=name):
                ast.parse((ROOT / name).read_text(encoding="utf-8"))


if __name__ == "__main__":
    unittest.main()
