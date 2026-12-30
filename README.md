# AEB2001N on macOS

A self-contained macOS wrapper for the official Windows AEB2001N installer. Wine 11.0, Mono, Gecko, fonts, native libraries, and the Rosetta workaround are included. The tested AEB release is **8.0.0.33**; USB/ECU communication was confirmed on an Apple M4 running macOS 15.6.

## Native Go protocol client

The independent client in [`go/`](go/README.md) includes **Prado View**, a native
desktop GUI with live petrol/gas injector timing charts. Its embedded Svelte UI
uses the system webview; it runs without Wine. See the [GUI guide](go/docs/gui.md).

The CLI inspects AEB binaries and
implements identification, scalar/vector/matrix reads, per-channel petrol/gas
timing capture and offline charts. See its [protocol notes](go/docs/protocol.md) for the recovered
wire format, timing scale, channel mapping and remaining validation work. The Go
client has not yet been validated against an ECU.

## Build

On the build Mac, install `just`, Python 3.9 or newer, and Xcode command-line tools. Apple Silicon also needs Apple's Rosetta support to run the Intel Windows compatibility runtime. No installed Wine, CrossOver, Homebrew LLVM, or existing Wine prefix is used by the build.

```sh
just build "/path/to/AEB_ v8.0.0.33.zip"
# Or supply the Windows installer directly:
just build "/path/to/setup __ AEB2001N __ S __ v8.0.0.33.exe"
```

The supplied file must be the official **Inno Setup installer**, or a ZIP containing one such installer. The build reads the version from the installer and checks it against the installed executable. Unsupported or ambiguous installer layouts fail without replacing the previous package.

The command:

1. Downloads and verifies the Wine runtime, Wine source, and standalone LLVM-mingw compiler pinned in `build-inputs.json`.
2. Builds `wow64cpu.dll` from source with the checked-in Rosetta patch and import definitions in `support/wine/`.
3. Creates a fresh Wine prefix, detaches links to the host's personal folders, and silently installs the supplied AEB package. The disposable prefix is stopped after the installer reports success, preventing its automatic AEB launch from being left running.
4. Compiles a universal Intel/Apple Silicon launcher, bundles the runtime and complete prepared environment, and ad-hoc signs the helper and outer app.
5. Audits native library dependencies, tests a fresh 32-bit Windows environment using both launcher architectures on Apple Silicon, and verifies the ZIP before publishing it.

Only these deliverables remain:

- `dist/AEB2001N.app`
- `dist/AEB2001N-portable.zip`

Downloads, extracted source, compiler files, build/test prefixes, logs, native launcher slices, and module caches live in a disposable `.aeb-build-*` directory. They are removed after success, errors, or normal interruption. Wine cleanup targets only the build's own prefixes. Existing output is replaced only after validation; the previous generated `dist/` contents are then removed. Quit an app running from `dist/` before replacing it.

```sh
just check  # Check the finished app, library dependencies, and ZIP.
just test   # Test installer handling and cleanup/rollback safety without Wine.
just clean  # Delete dist/ and abandoned build work; never installed user data.
```

`just clean` refuses to remove an active build's work. A hard-killed build can leave an abandoned work directory, which the next `just clean` removes after checking its recorded PID.

Pinned downloads make the software inputs reproducible. `Contents/Resources/build-info.json` records their hashes, the installer hash/version, Xcode version, and patched-DLL hash. Xcode is supplied by Apple and recorded rather than downloaded by this project; signatures and archive timestamps mean builds are **not promised to be byte-for-byte identical**. Downloads are intentionally not retained as a cache.

## Run and update

Unzip the transfer archive and copy the whole app to another compatible Mac. The destination needs **macOS 15 or newer**, Rosetta translation support on Apple Silicon, and any macOS driver required by the USB adapter. It does not need Wine or the build tools. The app is ad-hoc signed, not notarized or signed with a Developer ID, so another Mac may require macOS approval to open it.

Connect the USB adapter before opening the app. A single recognized serial adapter is mapped to **COM1**; with several adapters the app asks which to use. Choose COM1 in AEB. Serial adapters appear as `/dev/cu.usbserial-*` or another supported serial-device path.

Each future AEB version receives its own clean environment under:

```text
~/Library/Application Support/AEB2001N/Versions/<AEB version>/wineprefix
```

The already-used release **8.0.0.33** retains its original location for compatibility:

```text
~/Library/Application Support/AEB2001N/wineprefix
```

New versions do not upgrade or delete older environments. Export/copy saved ECU configurations explicitly when moving between versions or Macs. For example, configuration files for the original release are saved under:

```text
~/Library/Application Support/AEB2001N/wineprefix/drive_c/users/<macOS username>/Documents/MultipointInj/ConfigLPG/<configuration>.ml8
```

Windows profile names adapt to the destination macOS account on first launch. Saved files belong to Application Support, not the app bundle, and are never included from a live user environment during the build. Startup logs are in the environment's parent directory as `launch.log`.

## Compatibility fixes

The app carries a complete prebuilt Wine environment. Its preparation stamp is matched to the bundled `wine.inf` timestamp, avoiding unnecessary Wine configuration when copying or extracting the app changes file dates. The initial extraction still occurs once. Writable data stays outside the signed bundle.

Unmodified Wine 11.0 crashed in `wow64cpu.dll` on this Mac with a read access violation and `0xc0000029`. The build applies the Rosetta workaround from [WineHQ bug 60034](https://list.winehq.org/hyperkitty/list/wine-bugs@list.winehq.org/thread/SKCHXYF7PVVEPIGYWREW4SSRJNCL5YXL/), [attachment 81767](https://bugs.winehq.org/attachment.cgi?id=81767). Wine's LGPL text, the patch, and the loader-branding script are included in the app's Notices folder.

The native launcher opens the bundled `Contents/Helpers/AEB2001N.app` through Launch Services. `WINEARCH=wow64` keeps the 32-bit AEB program in that registered app process, preserving its AEB name and icon. Internal relative links also route Wine's child loader through the helper. No executable helper is created in Application Support. Reopening a version focuses its existing session.

Mono and Gecko are retained. Two optional video backends that require separate FFmpeg/GStreamer installations are omitted; they are not needed by the tested AEB workflow. `audit-app.py` checks all bundled native libraries and helper links for non-system external dependencies.

The minor child-window sizing difference remains: keeping the main window at its original size avoids oversized diagnosis windows. Calibration writes and firmware updates have not been independently validated.

## Sources

- [Wine macOS runtime releases](https://github.com/Gcenx/macOS_Wine_builds)
- [Wine source](https://github.com/wine-mirror/wine)
- [LLVM-mingw releases](https://github.com/mstorsjo/llvm-mingw/releases)

To update a prerequisite, change its version, URL, and verified SHA-256 in `build-inputs.json`, then rebuild and retest. AEB installer updates do not require changing that lock file.
