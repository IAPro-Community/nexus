"""Exercise the Linux installer against locally signed, disposable packages."""

import hashlib
import io
import json
import os
from pathlib import Path
import platform
import subprocess
import tarfile
import tempfile
import unittest

from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey


ROOT = Path(__file__).resolve().parents[1]
CLIENTS = ("nexus", "nexus-desktop", "nexus-hud")


@unittest.skipUnless(platform.system() == "Linux" and platform.machine() == "x86_64",
                     "Linux amd64 desktop bundle")
class LinuxBundle(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.target = self.root / "existing bin"
        self.target.mkdir()
        self.release = self.root / "v1.2.3"
        self.release.mkdir()
        self.tmp = self.root / "user's temp dir"
        self.tmp.mkdir()
        for name in CLIENTS:
            (self.target / name).write_text("previous " + name)
        # Only the disposable script receives the fixture public key.
        self.key = Ed25519PrivateKey.generate()
        pub = self.key.public_key().public_bytes(
            serialization.Encoding.Raw, serialization.PublicFormat.Raw
        ).hex()
        trusted = (ROOT / "UPDATE_PUBLIC_KEY").read_text().strip()
        script = (ROOT / "install.sh").read_text()
        self.assertIn('NEXUS_PUBKEY="' + trusted + '"', script)
        (self.root / "install.sh").write_text(script.replace(trusted, pub))
        self.artifacts = {}
        for name in CLIENTS:
            self.package(name, [name])

    def package(self, name, members):
        archive = self.release / (name + "_Linux_x86_64.tar.gz")
        with tarfile.open(archive, "w:gz") as tar:
            for member in members:
                body = b"""#!/bin/sh
echo '{"version":"1.2.3"}'
"""
                info = tarfile.TarInfo(member)
                info.mode = 0o755
                info.size = len(body)
                tar.addfile(info, io.BytesIO(body))
        self.artifacts[name] = {
            "url": archive.as_uri(),
            "sha256": hashlib.sha256(archive.read_bytes()).hexdigest(),
        }

    def install(self, *options, valid=True):
        data = json.dumps({"version": "1.2.3", "channel": "stable",
                           "artifacts": self.artifacts}).encode()
        (self.release / "update-manifest.json").write_bytes(data)
        signature = self.key.sign(data).hex() if valid else "invalid signature"
        (self.release / "update-manifest.sig").write_text(signature)
        return subprocess.run(
            ["bash", "install.sh", "--version=1.2.3", "--no-path", *options],
            cwd=self.root, capture_output=True, text=True, timeout=30,
            env={"HOME": str(self.root), "PATH": os.environ["PATH"],
                 "TMPDIR": str(self.tmp), "NEXUS_INSTALL_DIR": str(self.target),
                 "NEXUS_RELEASE_BASE_URL": self.root.as_uri()},
        )

    def assert_preserved(self):
        for name in CLIENTS:
            self.assertEqual((self.target / name).read_text(), "previous " + name)

    def test_verified_reinstall(self):
        for _ in range(2):
            result = self.install()
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            for name in CLIENTS:
                self.assertTrue(os.access(self.target / name, os.X_OK))
                self.assertIn("1.2.3", (self.target / name).read_text())

    def test_late_rename_failure_rolls_back_both_apps(self):
        # Inject a filesystem error in the disposable copy at the last rename.
        script = self.root / "install.sh"
        rename = "        os.replace(stage / name, target / name)"
        self.assertEqual(script.read_text().count(rename), 1)
        script.write_text(script.read_text().replace(
            rename,
            '        if name == "nexus": raise OSError("fixture rename failure")\n' + rename,
        ))
        result = self.install()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("fixture rename failure", result.stderr)
        self.assert_preserved()
        self.assertFalse(list(self.target.glob(".nexus-upgrade-*")))

    def test_missing_hud_preserves_old_bundle(self):
        del self.artifacts["nexus-hud"]
        result = self.install()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing from signed manifest", result.stderr)
        self.assert_preserved()

    def test_wrong_archive_cannot_supply_hud(self):
        self.package("nexus-desktop", ["nexus-desktop", "nexus-hud"])
        self.package("nexus-hud", ["other"])
        result = self.install()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("HUD executable missing", result.stderr)
        self.assert_preserved()

    def test_corrupt_hud_preserves_old_bundle(self):
        (self.release / "nexus-hud_Linux_x86_64.tar.gz").write_bytes(b"broken")
        result = self.install()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("checksum verification FAILED", result.stderr)
        self.assert_preserved()

    def test_invalid_signature_preserves_old_bundle(self):
        result = self.install(valid=False)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("signature verification failed", result.stderr)
        self.assert_preserved()

    def test_cli_only_preserves_graphical_apps(self):
        result = self.install("--no-desktop")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertTrue(os.access(self.target / "nexus", os.X_OK))
        for name in CLIENTS[1:]:
            self.assertEqual((self.target / name).read_text(), "previous " + name)


if __name__ == "__main__":
    unittest.main()
