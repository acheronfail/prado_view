import AppKit
import Foundation

final class Launcher: NSObject, NSApplicationDelegate {
    private let files = FileManager.default
    private var wine = ""
    private let smokeTest = CommandLine.arguments.contains("--smoke-test") || CommandLine.arguments.contains("--portable-smoke-test")
    private let portableTest = CommandLine.arguments.contains("--portable-smoke-test") || CommandLine.arguments.contains("--portable-gui-test")
    private let portableGUITest = CommandLine.arguments.contains("--portable-gui-test")
    private let portableTestData = ProcessInfo.processInfo.environment["AEB_BUILD_TEST_DATA"].map { URL(fileURLWithPath: $0) }
        ?? FileManager.default.temporaryDirectory.appendingPathComponent("AEB-portable-test-\(UUID().uuidString)")
    private var log: FileHandle?
    private var wineEntry: String?
    private var applicationExecutable = ""

    private var data: URL {
        if portableTest { return portableTestData }
        let support = files.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        if smokeTest { return support.appendingPathComponent("AEB2001N-Package-Test", isDirectory: true) }
        let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "unknown"
        // Retain the established location for the first version already in use.
        // Future AEB releases get independent profiles; no in-place migrations.
        let relative = version == "8.0.0.33" ? "AEB2001N" : "AEB2001N/Versions/\(version)"
        return support.appendingPathComponent(relative, isDirectory: true)
    }

    func applicationDidFinishLaunching(_ notification: Notification) {
        DispatchQueue.global(qos: .userInitiated).async {
            do {
                try self.launch()
                DispatchQueue.main.async { NSApp.terminate(nil) }
            } catch {
                self.log?.write(Data("\n\(error.localizedDescription)\n".utf8))
                if self.smokeTest || self.portableGUITest {
                    fputs("\(error.localizedDescription)\n", stderr)
                    exit(1)
                }
                DispatchQueue.main.async {
                    NSApp.activate(ignoringOtherApps: true)
                    let alert = NSAlert()
                    alert.messageText = "AEB2001N couldn’t start"
                    alert.informativeText = error.localizedDescription
                    alert.runModal()
                    NSApp.terminate(nil)
                }
            }
        }
    }

    private func problem(_ message: String) -> NSError {
        NSError(domain: "AEB2001N", code: 1, userInfo: [NSLocalizedDescriptionKey: message])
    }

    private func run(_ arguments: [String], environment: [String: String], directory: URL? = nil) throws {
        let process = Process()
        process.executableURL = URL(fileURLWithPath: wineEntry ?? wine)
        process.arguments = arguments
        process.environment = environment
        process.currentDirectoryURL = directory ?? data
        process.standardOutput = log
        process.standardError = log
        try process.run()
        process.waitUntilExit()
        guard process.terminationStatus == 0 else {
            throw problem("Wine exited with status \(process.terminationStatus). See \(data.appendingPathComponent("launch.log").path) for details.")
        }
    }

    private func choosePort(_ ports: [String]) -> String? {
        if ports.count <= 1 { return ports.first }
        return DispatchQueue.main.sync {
            NSApp.activate(ignoringOtherApps: true)
            let alert = NSAlert()
            alert.messageText = "Choose the AEB USB interface"
            alert.informativeText = "This device will appear as COM1 in AEB2001N."
            let choices = NSPopUpButton(frame: NSRect(x: 0, y: 0, width: 360, height: 26))
            choices.addItems(withTitles: ports)
            alert.accessoryView = choices
            alert.addButton(withTitle: "Use Interface")
            alert.addButton(withTitle: "Open Without Interface")
            return alert.runModal() == .alertFirstButtonReturn ? choices.titleOfSelectedItem : nil
        }
    }

    private func openGUIApplication(environment: [String: String]) throws {
        let configuration = NSWorkspace.OpenConfiguration()
        configuration.arguments = [applicationExecutable]
        configuration.environment = environment
        configuration.activates = true
        // Reopening the normal app focuses an existing session. Isolated tests
        // use their own instance so they never reuse the live ECU session.
        configuration.createsNewApplicationInstance = portableTest
        let completed = DispatchSemaphore(value: 0)
        var launchError: Error?
        NSWorkspace.shared.openApplication(at: Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/AEB2001N.app"), configuration: configuration) { application, error in
            launchError = error
            if let application = application {
                self.log?.write(Data("Launched macOS app: \(application.localizedName ?? "unknown"); PID \(application.processIdentifier); bundle \(application.bundleURL?.path ?? "unknown")\n".utf8))
                if self.portableGUITest, let tiff = application.icon?.tiffRepresentation,
                   let bitmap = NSBitmapImageRep(data: tiff), let png = bitmap.representation(using: .png, properties: [:]) {
                    try? png.write(to: self.data.appendingPathComponent("launched-app-icon.png"))
                }
            }
            completed.signal()
        }
        guard completed.wait(timeout: .now() + 60) == .success else { throw problem("macOS did not finish launching AEB2001N.") }
        if let launchError = launchError { throw launchError }
    }

    private func alignPreparedPrefix(_ prefix: URL, runtime: URL) throws {
        // This complete prefix was prepared with this exact bundled Wine build.
        // Copying/ZIP extraction may change wine.inf's mtime; matching it avoids
        // incorrectly running Wine's prefix-upgrade wizard on the prepared data.
        let inf = runtime.appendingPathComponent("share/wine/wine.inf")
        let attributes = try files.attributesOfItem(atPath: inf.path)
        guard let modified = attributes[.modificationDate] as? Date else { throw problem("The bundled Wine runtime is incomplete.") }
        let stamp = "\(Int(modified.timeIntervalSince1970))\n"
        let stampURL = prefix.appendingPathComponent(".update-timestamp")
        if (try? String(contentsOf: stampURL, encoding: .utf8)) != stamp {
            try stamp.write(to: stampURL, atomically: true, encoding: .utf8)
        }
    }

    private func relocateNewPrefix(_ prefix: URL, resources: URL, runtime: URL) throws {
        let originalUser = try String(contentsOf: resources.appendingPathComponent("SeedUser.txt"), encoding: .utf8).trimmingCharacters(in: .whitespacesAndNewlines)
        let currentUser = NSUserName()
        let users = prefix.appendingPathComponent("drive_c/users")
        let oldProfile = users.appendingPathComponent(originalUser)
        if originalUser != currentUser, files.fileExists(atPath: oldProfile.path) {
            try files.moveItem(at: oldProfile, to: users.appendingPathComponent(currentUser))
        }
        let runtimePath = ("Z:" + runtime.path.replacingOccurrences(of: "/", with: "\\")).replacingOccurrences(of: "\\", with: "\\\\")
        for name in ["system.reg", "user.reg", "userdef.reg"] {
            let registry = prefix.appendingPathComponent(name)
            var contents = try String(contentsOf: registry, encoding: .utf8)
            contents = contents.replacingOccurrences(of: "@AEB_WINE_RUNTIME@", with: runtimePath)
            contents = contents.replacingOccurrences(of: #"Z:\\Applications\\Wine Stable.app\\Contents\\Resources\\wine"#, with: runtimePath)
            if originalUser != currentUser { contents = contents.replacingOccurrences(of: originalUser, with: currentUser) }
            try contents.write(to: registry, atomically: true, encoding: .utf8)
        }
    }

    private func updateFontPaths(runtime: URL, environment: [String: String]) throws {
        let marker = data.appendingPathComponent("font-runtime-path.txt")
        if (try? String(contentsOf: marker, encoding: .utf8)) == runtime.path { return }
        func quote(_ value: String) -> String {
            value.replacingOccurrences(of: "\\", with: "\\\\").replacingOccurrences(of: "\"", with: "\\\"")
        }
        var registry = "Windows Registry Editor Version 5.00\r\n"
        let keys = [#"HKEY_CURRENT_USER\Software\Wine\Fonts\External Fonts"#,
                    #"HKEY_LOCAL_MACHINE\Software\Microsoft\Windows\CurrentVersion\Fonts"#,
                    #"HKEY_LOCAL_MACHINE\Software\Microsoft\Windows NT\CurrentVersion\Fonts"#]
        for key in keys {
            registry += "\r\n[\(key)]\r\n"
            for (name, filename) in [("Marlett", "marlett.ttf"), ("Symbol", "symbol.ttf")] {
                let path = "Z:" + runtime.appendingPathComponent("share/wine/fonts/\(filename)").path.replacingOccurrences(of: "/", with: "\\")
                registry += "\"\(name) (TrueType)\"=\"\(quote(path))\"\r\n"
            }
        }
        let file = data.appendingPathComponent("font-paths.reg")
        try registry.write(to: file, atomically: true, encoding: .utf16)
        for view in ["/reg:32", "/reg:64"] {
            try run(["reg", "import", file.path, view], environment: environment)
        }
        try runtime.path.write(to: marker, atomically: true, encoding: .utf8)
    }

    private func launch() throws {
        guard let resources = Bundle.main.resourceURL else { throw problem("The app bundle is incomplete.") }
        applicationExecutable = try String(contentsOf: resources.appendingPathComponent("AEBExecutable.txt"), encoding: .utf8)
            .trimmingCharacters(in: .whitespacesAndNewlines)
        let runtime = resources.appendingPathComponent("WineRuntime", isDirectory: true)
        wine = runtime.appendingPathComponent("bin/wine").path
        guard files.isExecutableFile(atPath: wine) else {
            throw problem("The bundled Wine runtime is missing. Copy the complete AEB2001N.app and try again.")
        }
        let version = Process()
        let output = Pipe()
        version.executableURL = URL(fileURLWithPath: wine)
        version.arguments = ["--version"]
        version.currentDirectoryURL = runtime
        version.standardOutput = output
        do { try version.run() }
        catch {
            throw problem("The bundled Intel Wine runtime couldn’t start. On an Apple Silicon Mac, install Apple's Rosetta support first. Details: \(error.localizedDescription)")
        }
        let versionText = String(data: output.fileHandleForReading.readDataToEndOfFile(), encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines) ?? "unknown"
        version.waitUntilExit()
        guard version.terminationStatus == 0, versionText == "wine-11.0" else {
            throw problem("This app’s Rosetta fix was tested with Wine 11.0. Found: \(versionText).")
        }
        try files.createDirectory(at: data, withIntermediateDirectories: true)
        let prefix = data.appendingPathComponent("wineprefix", isDirectory: true)
        if !files.fileExists(atPath: prefix.path) {
            // Rename only after the full copy succeeds, so an interrupted first launch is recoverable.
            let staging = data.appendingPathComponent("initializing-\(UUID().uuidString)")
            do {
                try files.createDirectory(at: staging, withIntermediateDirectories: true)
                let extract = Process()
                extract.executableURL = URL(fileURLWithPath: "/usr/bin/tar")
                extract.currentDirectoryURL = staging
                extract.arguments = ["-xzf", resources.appendingPathComponent("WinePrefix.tar.gz").path, "-C", staging.path]
                try extract.run()
                extract.waitUntilExit()
                guard extract.terminationStatus == 0 else { throw problem("Couldn’t unpack the bundled Wine environment.") }
                try relocateNewPrefix(staging, resources: resources, runtime: runtime)
                try files.moveItem(at: staging, to: prefix)
            } catch {
                try? files.removeItem(at: staging)
                throw error
            }
        }
        let logURL = data.appendingPathComponent("launch.log")
        files.createFile(atPath: logURL.path, contents: nil)
        log = try FileHandle(forWritingTo: logURL)
        defer {
            let handle = log
            log = nil
            try? handle?.close()
        }
        log?.write(Data("AEB2001N — \(Date()) — \(versionText)\n".utf8))
        let dll = prefix.appendingPathComponent("drive_c/windows/system32/wow64cpu.dll")
        let patchedDLL = resources.appendingPathComponent("wow64cpu.dll")
        let expected = try Data(contentsOf: patchedDLL)
        if (try? Data(contentsOf: dll)) != expected {
            try expected.write(to: dll, options: .atomic)
        }
        try alignPreparedPrefix(prefix, runtime: runtime)
        var environment = ProcessInfo.processInfo.environment
        // Ignore settings inherited from another Wine installation or shell.
        for name in Array(environment.keys) where name.hasPrefix("WINE") || name.hasPrefix("WINEDL") || name.hasPrefix("DYLD_") {
            environment.removeValue(forKey: name)
        }
        environment["WINEPREFIX"] = prefix.path
        environment["WINEARCH"] = "wow64"
        environment["WINEDLLOVERRIDES"] = "wow64cpu=n"
        environment["WINEDEBUG"] = "-all"
        environment["MVK_CONFIG_LOG_LEVEL"] = "0"
        wineEntry = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/AEB2001N.app/Contents/MacOS/AEB2001N").path
        // This is Wine's second-stage loader, already in its final application bundle.
        // Prevent its normal re-exec from discarding that bundle identity.
        environment["WINELOADERNOEXEC"] = "1"
        environment.removeValue(forKey: "__CFBundleIdentifier")
        try updateFontPaths(runtime: runtime, environment: environment)
        if smokeTest {
            try run(["C:\\windows\\syswow64\\cmd.exe", "/c", "ver"], environment: environment)
            try run(["C:\\windows\\syswow64\\reg.exe", "query", "HKCU\\Software\\MultipointInj\\Aeb", "/v", "MainPath"], environment: environment)
            print("Smoke test passed. Runtime: \(runtime.path). Data: \(data.path)")
            return
        }
        if portableGUITest {
            // Packaging verification only: use a fresh profile and never map a USB device.
            environment["WINEDEBUG"] = "+loaddll"
            print("Offline GUI test data: \(data.path)")
            try openGUIApplication(environment: environment)
            return
        }
        let ports = try files.contentsOfDirectory(atPath: "/dev").filter {
            $0.hasPrefix("cu.usb") || $0.hasPrefix("cu.SLAB_USB") || $0.hasPrefix("cu.wchusb")
        }.sorted().map { "/dev/" + $0 }
        let com1 = prefix.appendingPathComponent("dosdevices/com1")
        if let port = choosePort(ports) {
            if (try? files.destinationOfSymbolicLink(atPath: com1.path)) != port {
                // Only replace a Wine port link; preserve any unexpected real file.
                if (try? files.destinationOfSymbolicLink(atPath: com1.path)) != nil {
                    try files.removeItem(at: com1)
                }
                try files.createSymbolicLink(atPath: com1.path, withDestinationPath: port)
            }
            try run(["reg", "add", "HKLM\\Software\\Wine\\Ports", "/v", "COM1", "/t", "REG_SZ", "/d", port, "/f"], environment: environment)
            log?.write(Data("USB interface: \(port) → COM1\n".utf8))
        } else {
            // Remove a previous automatic mapping if its device is no longer selected.
            if (try? files.destinationOfSymbolicLink(atPath: com1.path)) != nil {
                try files.removeItem(at: com1)
                try? run(["reg", "delete", "HKLM\\Software\\Wine\\Ports", "/v", "COM1", "/f"], environment: environment)
            }
            log?.write(Data("No USB interface selected; opening offline.\n".utf8))
        }
        try openGUIApplication(environment: environment)
    }
}

let app = NSApplication.shared
let delegate = Launcher()
app.delegate = delegate
// Wine owns the visible windows and their Dock item. The waiting launcher
// remains an accessory so it doesn't add a second generic executable icon.
app.setActivationPolicy(.accessory)
app.run()
