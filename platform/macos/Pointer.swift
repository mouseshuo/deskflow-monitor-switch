// Companion to the macOS executable. No event taps or user-input payloads.
import AppKit
import ColorSync
import CoreGraphics
import Darwin
import Foundation

@MainActor
private func listDisplays() throws {
    var count: UInt32 = 0
    guard CGGetOnlineDisplayList(0, nil, &count) == .success else { exit(1) }
    var displays = [CGDirectDisplayID](repeating: 0, count: Int(count))
    if count > 0 {
        let limit = count
        guard CGGetOnlineDisplayList(limit, &displays, &count) == .success else { exit(1) }
    }
    var names = [CGDirectDisplayID: String]()
    for screen in NSScreen.screens {
        if let number = screen.deviceDescription[NSDeviceDescriptionKey("NSScreenNumber")] as? NSNumber {
            names[number.uint32Value] = screen.localizedName
        }
    }
    var rows = [[String: String]]()
    for id in displays.prefix(Int(count)) where CGDisplayIsBuiltin(id) == 0 {
        guard let uuid = CGDisplayCreateUUIDFromDisplayID(id)?.takeRetainedValue() else { continue }
        let key = CFUUIDCreateString(nil, uuid) as String
        rows.append(["UUID": key, "name": names[id] ?? "Display \(id)"])
    }
    FileHandle.standardOutput.write(try JSONSerialization.data(withJSONObject: rows))
}

// The count includes short presses between samples. Coalesce several events if
// the helper was suspended, and never replay a held button from before startup.
private func watchLeft() {
    let parent = getppid()
    guard parent > 1 else { return }
    func count() -> UInt32 {
        CGEventSource.counterForEventType(.combinedSessionState, eventType: .leftMouseDown)
    }
    var last = count()
    var edge: UInt8 = 1
    while getppid() == parent {
        usleep(10_000)
        let next = count()
        let delta = next &- last
        last = next
        if delta > 0 && delta < 16 && write(STDOUT_FILENO, &edge, 1) != 1 { return }
    }
}

switch Array(CommandLine.arguments.dropFirst()) {
case ["--list"]: try MainActor.assumeIsolated { try listDisplays() }
case ["--watch-left"]: watchLeft()
default: exit(64)
}
