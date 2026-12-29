import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Shell from 'gi://Shell';
import { Extension } from 'resource:///org/gnome/shell/extensions/extension.js';

const ID = /^[A-Za-z0-9_-]{1,64}$/;
const NAME = /^[A-Za-z0-9_.-]{1,96}\.png$/;
const time = () => GLib.get_monotonic_time();

export default class NexWaylandProbe extends Extension {
    enable() {
        this._busy = false;
        this._poll = 0;
        this._timers = new Set();
        this._root = GLib.getenv('NEXUS_WAYLAND_PROBE_DIR');
        if (!this._root || !GLib.path_is_absolute(this._root))
            throw new Error('NEXUS_WAYLAND_PROBE_DIR must be absolute');
        this._request = GLib.build_filenamev([this._root, 'request.json']);
        this._pointer = Clutter.get_default_backend().get_default_seat()
            .create_virtual_device(Clutter.InputDeviceType.POINTER_DEVICE);
        this._poll = GLib.timeout_add(GLib.PRIORITY_DEFAULT, 50, () => this._read());
    }

    disable() {
        if (this._poll)
            GLib.source_remove(this._poll);
        for (const id of this._timers)
            GLib.source_remove(id);
        this._timers.clear();
        this._pointer = null;
    }

    _later(ms, fn) {
        let id = 0;
        id = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
            this._timers.delete(id);
            fn();
            return GLib.SOURCE_REMOVE;
        });
        this._timers.add(id);
    }

    _reply(id, value) {
        try {
            const path = GLib.build_filenamev([this._root, `response-${id}.json`]);
            const temp = `${path}.tmp`;
            GLib.file_set_contents(temp, JSON.stringify({ id, ...value }));
            if (GLib.rename(temp, path) !== 0)
                throw new Error('response rename failed');
        } catch (error) {
            logError(error, 'Wayland probe response failed');
        }
    }

    _windows(pid) {
        return global.get_window_actors().map(actor => actor.meta_window)
            .filter(win => win && (pid === null || win.get_pid() === pid))
            .map(win => {
                const r = win.get_frame_rect();
                return {
                    pid: win.get_pid(),
                    appId: win.get_gtk_application_id?.() || win.get_sandboxed_app_id?.() || '',
                    title: win.get_title() || '',
                    frame: { x: r.x, y: r.y, width: r.width, height: r.height },
                    monitor: win.get_monitor(),
                };
            });
    }

    _click(req) {
        const { x, y } = req;
        if (!Number.isFinite(x) || !Number.isFinite(y)
            || x < 0 || y < 0 || x >= global.stage.width || y >= global.stage.height)
            throw new Error('pointer coordinates outside compositor stage');
        this._busy = true;
        this._pointer.notify_absolute_motion(time(), x, y);
        this._later(50, () => {
            try {
                this._pointer.notify_button(time(), Clutter.BUTTON_PRIMARY, Clutter.ButtonState.PRESSED);
                this._later(80, () => {
                    try {
                        this._pointer.notify_button(time(), Clutter.BUTTON_PRIMARY, Clutter.ButtonState.RELEASED);
                        this._reply(req.id, { ok: true, event: 'button-release-queued', x, y });
                    } catch (error) {
                        this._reply(req.id, { ok: false, error: error.message });
                    } finally {
                        this._busy = false;
                    }
                });
            } catch (error) {
                this._reply(req.id, { ok: false, error: error.message });
                this._busy = false;
            }
        });
    }

    _capture(req) {
        const { x, y, width, height, name } = req;
        if (![x, y, width, height].every(Number.isInteger)
            || x < 0 || y < 0 || width < 80 || height < 40
            || x + width > global.stage.width || y + height > global.stage.height
            || !NAME.test(name))
            throw new Error('invalid compositor capture request');
        const file = GLib.build_filenamev([this._root, name]);
        const stream = Gio.File.new_for_path(file).replace(
            null, false, Gio.FileCreateFlags.REPLACE_DESTINATION, null);
        const screenshot = new Shell.Screenshot();
        this._busy = true;
        try {
            screenshot.screenshot_area(x, y, width, height, stream, (source, result) => {
                try {
                    source.screenshot_area_finish(result);
                    stream.close(null);
                    this._reply(req.id, { ok: true, name, width, height });
                } catch (error) {
                    try { stream.close(null); } catch (_closeError) { }
                    this._reply(req.id, { ok: false, error: error.message });
                } finally {
                    this._busy = false;
                }
            });
        } catch (error) {
            this._busy = false;
            try { stream.close(null); } catch (_closeError) { }
            throw error;
        }
    }

    _dispatch(req) {
        if (!req || !ID.test(req.id || ''))
            return;
        try {
            if (req.op === 'ping') {
                this._reply(req.id, {
                    ok: true,
                    stage: { width: global.stage.width, height: global.stage.height },
                });
            } else if (req.op === 'windows') {
                const pid = req.pid ?? null;
                if (pid !== null && (!Number.isInteger(pid) || pid <= 0))
                    throw new Error('pid must be positive');
                this._reply(req.id, { ok: true, windows: this._windows(pid) });
            } else if (req.op === 'click') {
                this._click(req);
            } else if (req.op === 'capture') {
                this._capture(req);
            } else {
                throw new Error('unsupported operation');
            }
        } catch (error) {
            this._reply(req.id, { ok: false, error: error.message });
        }
    }

    _read() {
        if (this._busy || !GLib.file_test(this._request, GLib.FileTest.EXISTS))
            return GLib.SOURCE_CONTINUE;
        try {
            const [ok, data] = GLib.file_get_contents(this._request);
            if (!ok)
                return GLib.SOURCE_CONTINUE;
            const req = JSON.parse(new TextDecoder().decode(data));
            GLib.unlink(this._request);
            this._dispatch(req);
        } catch (error) {
            try { GLib.unlink(this._request); } catch (_unlinkError) { }
            logError(error, 'Wayland probe request rejected');
        }
        return GLib.SOURCE_CONTINUE;
    }
}
