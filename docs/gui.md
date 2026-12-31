# Prado View desktop GUI

Prado View records LPG and engine data, runs supervised injector checks
and reads Prado diagnostic codes and sensors. The Svelte/Tailwind UI
and uPlot charts are compiled into the Go executable. The native window uses
WKWebView on macOS, WebView2 on Windows and WebKitGTK on Linux. No Wine, Node.js,
network account, CDN or bundled Chromium is needed to run the finished app.

## Run

On macOS, open `bin/PradoView.app` from the repository root. The app starts
on **Connections**. Choose **Open recording** to review a JSONL file offline.

- **LPG** opens the live charts, LPG checks and configuration once the gas ECU is connected.
  Close the official AEB app before connecting the gas ECU over USB. For
  engine data, select **Connect OBD** on Connections. The adapter automatically
  polls fuel trims, coolant temperature, speed and A/C compressor state where
  supported. The same readings feed Diagnostics and OBD-only recordings.
  You can use either connection or both. Recording starts automatically.
  **Stop recording** keeps the connections open.
- **Read all systems** starts a [read-only vehicle scan](prado-obd.md#read-all-systems)
  directly from Connections when OBD is live. The overview links to each capture.
- **Diagnostics** opens the [Prado OBD reader](prado-obd.md) after **Connect OBD**
  receives engine data. Choose **Powertrain** for engine and transmission data,
  **ABS / VSC**, **Suspension**, **Body** or **Driver door** for an individual controller,
  or **Airbag SRS** for the
  [experimental airbag reader](prado-srs.md). Read progress and cancellation
  stay at the top while scrolling. The [SRS clear action](prado-srs.md#compare-readings-after-a-clear-request)
  appears in the **Airbag reset** row and requires a saved, recent snapshot.
  Switching controllers pauses engine polling briefly. LPG logging continues.

Switch directly between **LPG** and **Diagnostics** in the header. Leaving a
workspace restores owned injector overrides or cancels an active diagnostic
read or watch. Adapters stay connected and telemetry recording continues.
Manage adapters on **Connections**.

Use **Stop recording** in the header to finish and **Export recording** to
save JSONL or CSV from any workspace. Diagnostic journals are separate.
After disconnecting both adapters, choose **Review last recording** on
**Connections**. OBD-only playback shows engine charts without LPG controls.

To open a recording directly from the repository root on macOS, run
`open -a "$PWD/bin/PradoView.app" "path/to/recording.jsonl"`. To pass a
recording path as a command-line argument, use
`just run "path/to/recording.jsonl"` or `pradoview gui "path/to/recording.jsonl"`.

The macOS menu bar provides Prado View (About, Hide and Quit), Edit and Window
menus with standard keyboard shortcuts. Quit follows the same shutdown path as
closing the window, allowing the acquisition owner to finish its cleanup.

- During a supported live connection, **LPG → Configuration → Back up ECU** saves a fresh
  complete AEB-compatible `.ml8` backup to the export folder. Charts pause briefly
  during the read. **Cancel backup** stops the request without disconnecting. Finish injector/bank overrides
  first. **Save copy** saves the loaded configuration. Playback cannot produce ECU backups. Current support is
  MODELLO_2568D/11.52 with legacy protocol0, timing scale2560 and the verified
  capability/temperature profile. Other profiles report an error rather than
  producing an incomplete file. Backup does not change ECU settings.
- Petrol and gas have separate charts with matching channel colours and a
  shared time axis. Their vertical scales adjust independently so small
  differences remain visible; read the numbered millisecond axes when comparing.
- Click a chart’s name or chevron to collapse it to one row showing its name,
  data source and current values for visible signals. Values follow the latest
  sample in the displayed period, including paused and recording views.
  Alt-click (Option-click on macOS) expands or collapses all charts to match
  the clicked chart’s new state. Charts start expanded; choices persist across
  app launches in `PradoView/chart-preferences.json` under the user configuration
  directory, and apply to both combined and standalone OBD charts.
- Gas data is shown only while the ECU reports gas operation. Off/waiting
  intervals and unavailable channels remain gaps; they are not connected or
  replaced with zero.
- Channel buttons hide/show the same channel on both charts. Bank1 uses a
  blue/teal family and Bank2 a complementary copper/amber/gold family, with
  distinct injector shades shared by the lines, legend and tooltip. Hover
  tooltips prefer the left of the cursor to keep incoming data unobstructed;
  they flip right near the left edge and stay inside viewport bounds.
- The strip above each chart shows the observed time on gas, on petrol and
  switching to gas. Hatched sections identify switching even when the label
  cannot fit. Sampling gaps and inactive readings leave the strip blank.
- Dashed timeline annotations mark observed fuel changes, verified injector
  actions and fault clearing. They follow the selected time window and paused
  view. Action markers show request times. Closely spaced action labels are
  suppressed to preserve readability.
- Injector timings, pressure, temperature, battery voltage and engine speed
  (RPM) are stacked. Pressure plots gas pressure above manifold alongside
  manifold pressure. Temperature plots reducer and gas readings from the gas
  ECU alongside engine coolant from OBD when available. The OBD vehicle speed
  chart shows km/h on the same timeline as the fuel trims. Speed and its
  measurement timestamp are retained in recordings and CSV exports. Signal
  buttons hide/show individual pressure and temperature lines. All charts share
  the time window, hover cursor, pause and drag-to-zoom controls.
  Unavailable/inactive readings stay gaps, and extrapolated temperatures are
  omitted. Hover values include the fuel mode at that point in time.
- **LPG checks** opens ECU-reported faults, injector timings and petrol-substitution
  status. The captured ECU profile polls diagnosis every three seconds. Missing
  diagnosis in older/unsupported recordings is explicit; unknown fault bits are
  retained. JSONL retains raw
  diagnostic reads and replay recomputes them. CSV includes timing channels,
  manifold pressure, reducer/gas temperatures and battery voltage, recomputed
  from raw evidence. Unavailable new sensor columns stay empty.
  ECU operating time shows gas/petrol hours and minutes when both counter
  components are available. It is not a computed service-due interval.
- **LPG checks → Clear faults** appears for reported faults during a live supported
  session. It saves and syncs the diagnosis before issuing any clear, then reads
  status again. **Before clear** reveals the original reported faults and survives
  reopen/export. Active faults may return; clearing does not establish a repair.
  Operating-hour counters are preserved.
- **LPG checks → Petrol override** places one switch in each injector row (A/B/C and
  A'/B'/C' for the six-channel profile). On runs that channel on petrol; Off
  restores gas without changing other selections. Overrides remain selected
  until switched off, the connection closes or fuel operation changes. There is no
  channel selector or timed-check button. Fresh mask readback determines switch
  state; foreign masks and conflicting checks are refused. JSONL retains action/write/readback evidence, including
  restoration, and replay displays it without enabling controls.
- **LPG checks → Compare fuels** compares petrol injection times while running on
  petrol versus gas. It finds steady periods at similar RPM and manifold
  pressure in retained history and shows each channel's measured change.
  Use a warm engine at steady load. Missing/stale diagnosis, reported faults,
  selected overrides, cutoff and mismatched/missing channels prevent comparison.
  A result is a measurement, not a mechanical verdict or calibration instruction.
- **Pause view** freezes the charts while recording continues. Drag across a
  chart with the mouse to zoom into a time interval. On a touchscreen, touch
  and hold the plot or drag sideways to inspect readings. Swipe vertically to
  scroll the page. **Resume live** returns to the live view.
- To place a marker on a recording with a touchscreen, tap **Add marker**,
  then tap the desired time on a chart. Add an optional note in the editor.
  **Cancel placement** exits marker placement. With a mouse, click a chart
  to place a marker directly.
- Choose **Timeline** while live, or pause the charts to reveal it. During LPG
  playback it opens automatically. Move the chart window anywhere in the
  saved session, including while recording. The charts update as you drag.
  Scroll horizontally over any chart or hold **Shift** while scrolling to pan
  the same window. Choose a shorter chart window or zoom in to inspect a
  smaller range. **Reset view** returns replay to the end.
- **Disconnect** releases the adapter and leaves the data available to
  inspect. **Export recording** copies either raw JSONL or CSV to Downloads. JSONL includes
  the original packets, timebase, individual receipt times and calibration
  evidence. CSV includes a `simulated` column.
- **Open recording** accepts these JSONL files, CLI monitor output and imported
  Wine captures. Cached engineering values are recomputed from the raw evidence.
  Recordings are validated and indexed in a temporary file for timeline
  navigation and export. Prado View removes it when you open another recording,
  connect, or quit normally. Previously simulated recordings retain their label.

The six active entries are labelled A/B/C and A'/B'/C', grouped under Bank1
and Bank2. Existing recordings retain their original numeric group fields; only
the technician-facing labels change. These are
**app display groups**, not established physical cylinder numbers or engine
banks. No firing order or vehicle wiring map has been assumed. The chart can
also display the other recovered channels when an ECU supplies them.

The current ECU's identification, timing scale and calibration profile are
supported. Direct read/live-chart validation passed on2026-11-09; see
hardware-validation.md. Fuel selection, individual bank overrides and configuration backup passed on
the vehicle. Timed single-injector checks and fault clearing remain unvalidated. Read-only serial
requests still require an available, powered ECU; identification and polling do
not start the engine or enable gas. Exposed writes include fuel selection, bank overrides, the one-channel
petrol-substitution check and fault clearing. Calibration editing, operating-hour resets and firmware operations
are not exposed.

## Build

Use Go 1.25+, Node.js 22.18+ with npm, Python 3, and the platform's native C/C++
compiler. From the repository root, omit the platform to build for the current
OS, or select a target explicitly:

```sh
just build          # Current platform
just build windows  # Windows x64; uses Zig when cross-compiling
just build macos    # macOS (requires a Mac)
just build linux    # Linux (requires its native libraries/toolchain)
```

The Python entry point accepts the same optional platform (`macos`, `darwin`,
`windows` or `linux`):

```sh
python3 scripts/build-gui.py
# Or, on this Mac:
python3 scripts/build-gui.py windows
```

The script installs locked frontend dependencies, checks/types/tests the UI,
builds the embedded assets and compiles a native executable. It also collects
runtime licenses. Output is ignored by Git:

| Platform | Native prerequisite | Output |
| --- | --- | --- |
| macOS | Xcode command-line tools; target macOS 13.3+ | `bin/PradoView.app` (ad-hoc signed) |
| Windows | Zig 0.16+ (`scoop install zig`) or MinGW-w64 C/C++ and windres on PATH; WebView2 runtime | `bin/PradoView.exe` |
| Linux | C/C++, pkg-config, GTK3 and WebKitGTK development/runtime libraries | `bin/pradoview` |

On Debian-based Linux systems, install the native prerequisites with
`sudo apt-get install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`.

The silver Prado icon is shared by the header, browser favicon and native
window. macOS bundles include `PradoView.icns` for Finder and the Dock; Windows
builds embed a multi-resolution icon in the executable (set `WINDRES` if the
MinGW resource compiler is not on PATH; Zig supplies its own). Linux builds include `pradoview.svg` and a
`pradoview.desktop` launcher beside the binary. The launcher points at that build
directory; rebuild after moving it. Desktop environments may require marking the
launcher trusted before use. No launcher is installed into system directories.

The editable artwork is `web/public/icon.svg`. After changing it, run
`python3 scripts/generate-icons.py` on macOS (requires librsvg's `rsvg-convert`
and Apple's `iconutil`), then
rebuild the app. Generated PNG/ICO/ICNS files are checked in, so ordinary builds
need no image conversion tools. macOS artwork uses a padded, continuous-corner
shape and the same multi-resolution ICNS for the bundle and running app. The
build refreshes that bundle's Launch Services registration so Finder picks up
icon changes. Native windows embed the artwork (ICNS on macOS, PNG elsewhere)
so direct `go run -tags desktop ./cmd/pradoview gui` launches also use the icon.

On Linux the build script selects WebKitGTK 4.1 when installed, otherwise the
binding's 4.0 dependency. A per-build pkg-config adapter changes the older Go
binding's package name; its native implementation supports both libraries. This
changes no system files. On 2026-11-11 the native Linux amd64 build launched
with WebKitGTK 2.52.6 on TUXEDO OS (Debian base) and shut down cleanly on
SIGINT. The browser UI passed demo telemetry, recording, pause, diagnostics
and disconnect checks. Both PTY serial smoke scripts passed against the native
binary, including restoration of terminal settings after a checksum failure.
Physical Linux USB/ECU communication and native file-picker interaction remain
unverified. Debian's packaged Go license location is supported by the notices
generator. The shared backend and serial code also cross-compile for Windows.

On Windows, build from PowerShell with Go, Node.js 22.18+ (or Node.js 24),
Python 3 and Zig on PATH:

```powershell
python scripts/build-gui.py
.\bin\PradoView.exe
```

The build automatically selects `zig cc`, `zig c++` and `zig rc` when MinGW
is absent on Windows. When targeting Windows from another OS, it selects Zig
even if the host has GCC. Windows cross-builds default to `amd64`; set `GOARCH`
to override the architecture. Explicit `CC`, `CXX` and `WINDRES` settings take
precedence. Zig's first build also compiles its Windows runtime libraries and can take several
minutes; subsequent builds reuse its cache. The finished application needs the
Microsoft Edge WebView2 runtime, but no compiler or Node installation. Use
Windows adapter names such as `COM3` or `COM12` for CLI `--device` arguments.

Linux cross-builds need explicit `CC`, `CXX` and `PKG_CONFIG` settings pointing
at a Linux toolchain and target GTK3/WebKitGTK development libraries. Zig alone
does not supply these libraries. macOS builds require Xcode command-line tools
on a Mac. Platform/toolchain selection is checked before installing frontend
dependencies.

For a browser-hosted build without native webview dependencies:

```sh
go build -o pradoview ./cmd/pradoview
./pradoview gui --browser
# Or serve only; the printed URL is private to that launch.
./pradoview gui --no-open
```

Browser mode runs until Ctrl-C. Closing the native window stops capture and
shuts down its server. A normal build preserves the existing CLI; a native
`-tags desktop` build opens the GUI when launched with no arguments.

Useful development options (not normal mechanic-facing controls):

```sh
./pradoview gui --no-open --data-dir /tmp/pradoview-test
./pradoview gui --device /dev/ttys012       # explicit adapter omitted by discovery
```

`--data-dir` keeps sessions and exports under that directory for tests. Normal
sessions are automatically stored under `os.UserConfigDir()/PradoView/sessions`:
Library/Application Support on macOS, AppData/Roaming on Windows and the user
config directory on Linux. **Export recording** creates a separate copy in Downloads and
refuses to overwrite existing files. No recording is automatically deleted.

## Implementation

- `internal/acquisition`: exclusive reader ownership, identification/session
  handshake, timebase, calibration context, packets 1/4/5, and deterministic close.
- `internal/gui`: capture lifecycle, private session files, JSONL/CSV export,
  validated replay, bounded chart history and server-sent events.
- `internal/desktop`: native webview behind `desktop`/cgo build tags, plus a
  browser alternative. `cmd/pradoview gui` hosts the same embedded bundle in either.
- `web/src`: the UI and chart presentation; compiled assets are checked in at
  `internal/gui/assets` so `go build` does not require npm.

The server listens only on a random IPv4 loopback port. Each launch has a random
URL path, validates Host and Origin, and loads only its own assets. Slow clients
are disconnected rather than blocking ECU capture; reconnection restores the
retained history. One recording owns the serial port at a time. Read/checksum
errors terminate capture, retain the last good samples and release the port.

Recent chart history is bounded to 9,000 samples (about 30 minutes at the
nominal 5 Hz). Recordings and exports retain the full session. The timeline
seeks by timestamp into the file and loads only the selected chart window.
Sample arrays use shallow Svelte reactivity, channel
metadata is stable, paused charts do not redraw on incoming samples, and the
30-minute overview paints at 1 Hz while capture and scalar readings continue
at their normal rate. All received points are retained; there is no smoothing
or interpolation across gaps. A drag temporarily holds chart redraws so live
updates cannot cancel the selection.

Packet reads are sequential, with host receipt timestamps. These are reported
pulse widths, not simultaneous cycle-by-cycle injector waveforms. Channel spread
is a comparison aid and does not by itself diagnose an injector or mixture fault.

## Verification

```sh
go test -timeout 30m ./...
go test -race ./internal/gui
go vet ./...
CGO_ENABLED=0 go test -timeout 30m ./...
(cd web && npm run check && npm test)
# From the repository root, after building the CLI:
python3 research/serial_smoke.py /path/to/pradoview
python3 research/gui_serial_smoke.py /path/to/pradoview
```

The GUI serial test uses a real native serial transport connected to a PTY ECU.
It exercises SSE delivery, the captured legacy version fallback, calibration,
six-channel timing/scales, checksum failure, retained data, port restoration,
export and reopening. It never opens a physical serial adapter.

Controller tests cover recording ownership, disconnects, invalid file rejection,
complete export beyond chart retention, demo provenance, slow subscribers and
loopback API boundaries. Frontend tests cover gas-off gaps, missing versus zero
values and fractional time labels after zooming. Native visual passes cover
initial/recording/stopped states, channel toggles, pause, saving, normal window
fit and full-history responsiveness. Browser checks cover the compact layout
and recording file chooser. A browser pass also verified drag zoom, live resume
  and fuel/action markers on timing and pressure charts. Car testing and further
native UI checks remain separate validation steps; Linux startup and PTY
transport checks are described above.

## Fuel and bank controls

During live recording, the Fuel tile offers Use petrol / Use gas. The captured
ECU profile uses the recovered AEB momentary handshake, fresh flag reads, ACKs,
control readback and observed fuel mode. An unverified pulse release stops the
session and is reported explicitly. Other flag bits are preserved. Gas operation
still depends on ECU changeover conditions; a request may report waiting.

Checks provides independent petrol override switches in the injector table.
The underlying shared-mask control retains lifecycle restoration and rejects
external changes. Earlier bank-wide hardware tests passed; the new individual
row endpoint is covered by ECU-peer, controller/replay and native demo checks,
and has not yet been tested on the vehicle. See hardware-validation.md.

## Docked LPG checks

Open **LPG checks** from the chart toolbar. At desktop widths it occupies a
350px right panel beside the charts. At narrower widths it
opens above the charts and can be resized vertically. Opening it on a
small window brings the chart toolbar into view. Faults and six injector
override switches stay prominent; operating time and fuel comparison expand on
demand. The panel scrolls independently and its close button returns keyboard
focus to the toolbar. Opening/closing it preserves chart pause, selections,
zoom and diagnostic disclosure/comparison state. It never stops acquisition.

## Telemetry recording

Prado View starts a JSONL recording when the gas ECU or Engine OBD connects.
With both vehicle adapters connected, they share one recording. If one
disconnects, recording continues for the other. Disconnecting the last source
closes the file. Engine OBD recordings can be reopened in Prado View and exported
as JSONL or CSV.

**Stop recording** closes the file and leaves live charts, diagnostics, fuel
selection and injector overrides running. Use **Record** to start a new file or
**Export recording** to export the completed recording. Calibration travels with each
gas ECU snapshot, so recordings begun mid-connection remain replayable.

The header timer shows elapsed recording time. While the OBD adapter reads
another controller, engine polling can pause. Charts and exports keep the
original measurement times, including gaps between samples.

With recording off, telemetry stays in bounded chart history. Maintenance
actions retain separate JSONL audit files under the data directory's `actions/`,
including diagnosis preserved and synced before a fault clear. Configuration
backups are explicit saves and also work without telemetry recording.

## Configuration edit controls

Setup cards have one Edit action at the top right. It opens the whole section;
Cancel discards its draft, and Review changes stages changed fields into one
complete candidate and opens a single comparison. File transformations run in
dependency order before comparison; a failed transformation leaves the original
snapshot and draft intact. Reviewing never writes the ECU. The existing explicit
Load action and backup/readback workflow remain the write boundary.

Staged boolean settings use checkboxes. Live fuel and injector overrides retain
one-press switches because they act immediately. Map/curve editors use the same
compact Edit control; disclosure editors put it at the top of their open content.
Cancel precedes Review changes, with actions aligned right. Explicit map/reset,
level-capture and calibration actions retain their distinct labels.

## Desktop updates

Install the first Prado View release manually from GitHub Releases. Extract
the ZIP to a writable folder and keep the original names. On macOS move
`PradoView.app` out of Downloads before launching. On Windows and Linux
keep `PradoView-NOTICES.txt` next to the executable. Existing GasScope users
continue to use their old data folder if no PradoView folder exists.

Open **Settings** in the header to see the installed version or choose
**System**, **Light** or **Dark** appearance. Release builds check GitHub on
startup. Choose **Check for updates** in Settings to check again.
Save your work,
disconnect the LPG and OBD adapters and choose **Install and restart**.
The bar tracks the download and estimates the remaining transfer time.
Verification, unpacking and restart are shown separately.
The app verifies the Ed25519 signature and the archive size and SHA-256
before extracting it. It checks both connections again before shutdown.
On macOS the helper reopens the installed app through Launch Services so
Bluetooth permission follows the new bundle. The helper restores the old
files if the replacement UI fails to start.
If an interrupted install leaves a `.pradoview-update/old` folder, preserve
it for recovery. Local development builds and browser mode show `dev` and disable
**Check for updates**.

### Publishing

On pushes to master and pull requests, Prado View runs the Go tests,
frontend checks and tests, and a Linux amd64 desktop build. New commits
cancel superseded CI runs on the same branch or pull request.

For a full build, choose **Actions → Prado View → Run workflow**. This runs
the tests and uploads development ZIPs for macOS arm64 and amd64, Windows
amd64 and Linux amd64 as workflow artifacts. Manual runs never publish,
even when started from a tag.

Linux checks, tests and builds the frontend once. Every desktop job embeds
that same bundle and uses the accompanying package metadata for license
notices. Local desktop builds still build the frontend by default.

CI prefers an installed Go 1.x toolchain that meets the minimum in `go.mod`.
Desktop builds and tests use the same Go build cache on each runner.

One `macos-26-intel` runner builds, signs, packages and tests both Mac
architectures separately. If Intel runners are busy, set the repository Actions variable
`PRADOVIEW_MACOS_RUNNER` to `macos-26` for Apple Silicon on subsequent runs.
Remove the variable to return to the default.

Pushing a stable `vMAJOR.MINOR.PATCH` tag builds all four targets and
publishes the ZIPs with `update.json` and `update.json.sig`. Release
publication is queued separately from ordinary CI.
Manual and tagged macOS builds use the
[dist-tools Apple release action](https://github.com/acheronfail/dist-tools/tree/v1.2.1/actions/apple-release)
to sign each app with Developer ID, submit it to Apple for notarization and
staple the ticket before packaging. Both ZIPs must pass the updater tests
before upload. If signing or notarization fails, the release stops.
Local builds never submit anything to Apple.

The Mac job uses `APPLE_NOTARY_AUTH_MODE=api-team` and the repository
secrets synced by dist-tools. Apple signing is separate from signing the
update manifest.

The workflow embeds the repository name and the Actions variable
`PRADOVIEW_UPDATE_PUBLIC_KEY`. Only the release signing step reads the
Actions secret `PRADOVIEW_UPDATE_SEED`. Both are base64-encoded 32-byte
values from one Ed25519 key pair. Keep the same key pair across releases.
The updater uses anonymous HTTPS, so make the repository public before
distributing the first release. Publish after renaming so the embedded
URL uses the intended repository name.
