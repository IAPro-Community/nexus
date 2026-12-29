#!/usr/bin/env python3
"""Private GTK4 click target for a future Wayland click-through probe."""
import json
import os
from pathlib import Path
import tempfile
import time

import gi

gi.require_version("Gtk", "4.0")
from gi.repository import Gio, Gtk


APP_ID = "org.iapro.NexWaylandClickTarget"


def receipt_path() -> Path:
    root_value = os.environ.get("NEXUS_WAYLAND_PROBE_DIR")
    receipt_value = os.environ.get("NEXUS_WAYLAND_RECEIPT")
    if not root_value or not receipt_value:
        raise RuntimeError("private probe directory and receipt path are required")
    root = Path(root_value).resolve(strict=True)
    receipt = Path(receipt_value).resolve(strict=False)
    if receipt != root / "click-receipt.json":
        raise RuntimeError("receipt must be click-receipt.json inside the private probe directory")
    if root.stat().st_mode & 0o077:
        raise RuntimeError("private probe directory must have mode 0700")
    return receipt


def write_receipt(path: Path, count: int) -> None:
    payload = {
        "app_id": APP_ID,
        "click_count": count,
        "received_at_monotonic_us": time.monotonic_ns() // 1000,
    }
    with tempfile.NamedTemporaryFile(
        mode="w", encoding="utf-8", dir=path.parent, prefix=".receipt-", delete=False
    ) as temporary:
        temporary_path = Path(temporary.name)
        os.chmod(temporary_path, 0o600)
        json.dump(payload, temporary, separators=(",", ":"))
        temporary.flush()
        os.fsync(temporary.fileno())
    os.replace(temporary_path, path)


def main() -> int:
    path = receipt_path()
    count = 0
    app = Gtk.Application(
        application_id=APP_ID,
        flags=Gio.ApplicationFlags.NON_UNIQUE,
    )

    def on_activate(application: Gtk.Application) -> None:
        window = Gtk.ApplicationWindow(application=application)
        window.set_title(APP_ID)
        window.set_decorated(False)
        target = Gtk.Button(label="NEXUS WAYLAND CLICK TARGET")
        target.set_hexpand(True)
        target.set_vexpand(True)

        provider = Gtk.CssProvider()
        provider.load_from_data(
            b"button { background: #b83220; color: #ffffff; } "
            b"label { font-size: 42px; font-weight: 700; }"
        )
        Gtk.StyleContext.add_provider_for_display(
            window.get_display(), provider, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION
        )

        def on_click(_button: Gtk.Button) -> None:
            nonlocal count
            count += 1
            write_receipt(path, count)

        target.connect("clicked", on_click)
        window.set_child(target)
        window.fullscreen()
        window.present()

    app.connect("activate", on_activate)
    return app.run([])


if __name__ == "__main__":
    raise SystemExit(main())
