// Menu bar companion for the Go controller. State flows over stdin and the
// only outbound data is the name of an explicitly selected menu action.
import AppKit
import Darwin
import Dispatch
import Foundation

private struct ControllerState: Decodable {
    let configured: Bool
    let paused: Bool
    let armed: Bool
    let side: String
    let input: Int
}

@MainActor
private final class MenuBar: NSObject {
    private let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    private let menu = NSMenu()
    private let status = NSMenuItem()
    private var commands: [String: NSMenuItem] = [:]
    private let chinese = Locale.preferredLanguages.first?.lowercased().hasPrefix("zh") == true
    private var pending = Data()
    private var pipe: DispatchSourceRead?
    private var stopping = false

    private func label(_ zh: String, _ en: String) -> String { chinese ? zh : en }

    private func action(_ id: String, _ title: String) {
        let option = NSMenuItem(title: title, action: #selector(selected(_:)), keyEquivalent: "")
        option.target = self
        option.representedObject = id
        commands[id] = option
        menu.addItem(option)
    }

    func run() {
        menu.autoenablesItems = false
        status.isEnabled = false
        menu.addItem(status)
        menu.addItem(.separator())
        action("open", label("打开控制面板", "Open Control Panel"))
        action("local", label("切到本机", "Switch to This Computer"))
        action("remote", label("切到另一台电脑", "Switch to Other Computer"))
        menu.addItem(.separator())
        action("confirm", label("确认切屏", "Confirm Switch"))
        action("pause-toggle", "")
        menu.addItem(.separator())
        action("quit", label("退出", "Quit Deskflow Monitor Switch"))
        item.menu = menu
        update(ControllerState(configured: false, paused: false, armed: false, side: "", input: 0))

        let source = DispatchSource.makeReadSource(fileDescriptor: STDIN_FILENO, queue: .main)
        source.setEventHandler { [weak self] in
            MainActor.assumeIsolated { self?.readState() }
        }
        pipe = source
        source.resume()
    }

    private func update(_ state: ControllerState) {
        let symbol: String
        var detail: String
        if !state.configured {
            symbol = "display"
            detail = label("请先配置显示器", "Set up a monitor")
        } else if state.paused {
            symbol = "pause.circle"
            detail = label("自动切屏已暂停", "Auto-switching paused")
        } else if state.armed {
            symbol = "cursorarrow.click"
            detail = label("等待单击确认", "Waiting for click")
        } else {
            symbol = "display.2"
            switch state.side {
            case "local": detail = label("光标在本机", "Pointer on this computer")
            case "remote": detail = label("光标在另一台电脑", "Pointer on other computer")
            default: detail = label("等待 Deskflow", "Waiting for Deskflow")
            }
        }
        if (1...255).contains(state.input) {
            detail += label(" · 输入源 \(state.input)", " · Input \(state.input)")
        }
        status.title = detail
        item.button?.toolTip = "Deskflow Monitor Switch · \(detail)"
        if #available(macOS 11, *),
           let image = NSImage(systemSymbolName: symbol, accessibilityDescription: detail) {
            image.isTemplate = true
            item.button?.title = ""
            item.button?.image = image
        } else {
            item.button?.image = nil
            item.button?.title = "DMS"
        }
        commands["local"]?.isEnabled = state.configured
        commands["remote"]?.isEnabled = state.configured
        commands["confirm"]?.isEnabled = state.configured && !state.paused && state.armed
        commands["pause-toggle"]?.isEnabled = state.configured
        commands["pause-toggle"]?.title = state.paused
            ? label("恢复自动切屏", "Resume Auto-Switching")
            : label("暂停自动切屏", "Pause Auto-Switching")
    }

    @objc private func selected(_ sender: NSMenuItem) {
        guard let id = sender.representedObject as? String, commands[id] === sender else { return }
        let message = Array((id + "\n").utf8)
        let sent = message.withUnsafeBytes { bytes in
            Darwin.write(STDOUT_FILENO, bytes.baseAddress, bytes.count)
        }
        if sent != message.count || id == "quit" { shutdown() }
    }

    private func readState() {
        var bytes = [UInt8](repeating: 0, count: 2048)
        let n = bytes.withUnsafeMutableBytes { buffer in
            Darwin.read(STDIN_FILENO, buffer.baseAddress, buffer.count)
        }
        if n < 0 && (errno == EINTR || errno == EAGAIN) { return }
        // The parent is the only writer. EOF also covers an unexpected exit.
        guard n > 0 else { shutdown(); return }
        pending.append(contentsOf: bytes.prefix(n))
        while let separator = pending.firstIndex(of: 10) {
            let line = Data(pending[..<separator])
            pending.removeSubrange(...separator)
            guard let state = try? JSONDecoder().decode(ControllerState.self, from: line) else {
                shutdown()
                return
            }
            update(state)
        }
        if pending.count > 4096 { shutdown() }
    }

    private func shutdown() {
        guard !stopping else { return }
        stopping = true
        pipe?.cancel()
        NSStatusBar.system.removeStatusItem(item)
        NSApp.terminate(nil)
    }
}

MainActor.assumeIsolated {
    let app = NSApplication.shared
    app.setActivationPolicy(.accessory)
    let tray = MenuBar()
    tray.run()
    withExtendedLifetime(tray) { app.run() }
}
