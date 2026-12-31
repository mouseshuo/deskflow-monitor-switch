"""Optional GTK 3 tray for Deskflow Monitor Switch, embedded by Go."""

import os


def text(zh, en):
    language = (os.getenv("LC_ALL") or os.getenv("LC_MESSAGES")
                or os.getenv("LANGUAGE") or os.getenv("LANG") or "en")
    return zh if language.lower().startswith("zh") else en


def labels(frame):
    configured, paused, armed, side, source = frame.decode("ascii").split()
    configured = configured == "true"
    paused = paused == "true"
    armed = armed == "true" and side in ("local", "remote")
    can_confirm = configured and armed and not paused
    if not configured:
        status = text("请先配置显示器", "Setup required")
    elif paused:
        status = text("自动切换已暂停", "Auto-switch paused")
    elif can_confirm:
        status = text("等待确认", "Awaiting confirmation")
    else:
        status = {"local": text("光标在本机", "Pointer on this computer"),
                  "remote": text("光标在另一台电脑", "Pointer on other computer")
                  }.get(side, text("等待 Deskflow", "Waiting for Deskflow"))
    if source != "0" and configured:
        status += text(" · 输入源 ", " · Input ") + source
    toggle = (text("恢复自动切换", "Resume auto-switch") if paused else
              text("暂停自动切换", "Pause auto-switch"))
    return status, toggle, configured, can_confirm


def main():
    try:
        import gi
        gi.require_version("Gtk", "3.0")
        from gi.repository import GLib, Gtk
    except (ImportError, ValueError):
        print("no-gtk", flush=True)
        return 1
    try:
        gi.require_version("AyatanaAppIndicator3", "0.1")
        from gi.repository import AyatanaAppIndicator3 as Indicator
    except (ImportError, ValueError):
        try:
            gi.require_version("AppIndicator3", "0.1")
            from gi.repository import AppIndicator3 as Indicator
        except (ImportError, ValueError):
            print("no-indicator", flush=True)
            return 1

    initialized = Gtk.init_check([])
    if not (initialized[0] if isinstance(initialized, tuple) else initialized):
        print("no-display", flush=True)
        return 1

    indicator = Indicator.Indicator.new(
        "deskflow-monitor-switch", "video-display",
        Indicator.IndicatorCategory.APPLICATION_STATUS)
    if hasattr(indicator, "set_title"):
        indicator.set_title("Deskflow Monitor Switch")
    menu = Gtk.Menu()
    actions = {}

    def item(name, action=None):
        entry = Gtk.MenuItem.new_with_label(name)
        menu.append(entry)
        if action is not None:
            actions[action] = entry
            entry.connect("activate", lambda _: print(action, flush=True))
        else:
            entry.set_sensitive(False)
        return entry

    status = item("Deskflow Monitor Switch")
    item(text("打开控制面板", "Open control panel"), "open")
    menu.append(Gtk.SeparatorMenuItem())
    item(text("切到本机", "Switch to this computer"), "local")
    item(text("切到另一台电脑", "Switch to other computer"), "remote")
    item(text("确认切换", "Confirm switch"), "confirm")
    item(text("暂停自动切换", "Pause auto-switch"), "pause-toggle")
    menu.append(Gtk.SeparatorMenuItem())
    item(text("退出", "Quit"), "quit")

    def update(frame):
        message, toggle, configured, can_confirm = labels(frame)
        status.set_label(message)
        for key in ("local", "remote", "pause-toggle"):
            actions[key].set_sensitive(configured)
        actions["pause-toggle"].set_label(toggle)
        actions["confirm"].set_sensitive(can_confirm)

    update(b"false false false unknown 0")
    menu.show_all()
    indicator.set_menu(menu)
    indicator.set_status(Indicator.IndicatorStatus.ACTIVE)
    pending = bytearray()
    flags = GLib.IOCondition
    closed = flags.HUP | flags.ERR | flags.NVAL

    def receive(_source, condition):
        if condition & closed:
            Gtk.main_quit()
            return False
        try:
            chunk = os.read(0, 4096)
            if not chunk:
                Gtk.main_quit()
                return False
            pending.extend(chunk)
            while b"\n" in pending:
                frame, _, rest = pending.partition(b"\n")
                pending[:] = rest
                update(frame)
            if len(pending) > 128:
                raise ValueError("invalid tray state")
        except (OSError, ValueError):
            Gtk.main_quit()
            return False
        return True

    # The controller owns the write end of stdin. Closing it removes the
    # indicator even if the parent exits unexpectedly, without polling.
    GLib.io_add_watch(0, GLib.PRIORITY_DEFAULT, flags.IN | closed, receive)
    print("ready", flush=True)
    try:
        Gtk.main()
    finally:
        indicator.set_status(Indicator.IndicatorStatus.PASSIVE)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
