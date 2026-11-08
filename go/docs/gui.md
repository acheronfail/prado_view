# GasScope desktop GUI

GasScope is a local injector timing recorder with supervised injector checks. The Svelte/Tailwind UI
and uPlot charts are compiled into the Go executable. The native window uses
WKWebView on macOS, WebView2 on Windows and WebKitGTK on Linux. No Wine, Node.js,
network account, CDN or bundled Chromium is needed to run the finished app.

## Run

On this Mac, open `go/bin/GasScope.app` from the repository root. Choose
**Try the demo** to explore without a cable. To use the ECU, close the official
AEB app, select **Vehicle ECU** and the USB adapter, then **Start recording**.

The macOS menu bar provides GasScope (About, Hide and Quit), Edit and Window
menus with standard keyboard shortcuts. Quit follows the same shutdown path as
closing the window, allowing the acquisition owner to finish its cleanup.

- During a supported live recording, **Save → ECU configuration** saves a fresh
  complete AEB-compatible `.ml8` backup to the export folder. Charts pause briefly
  during the read; **Stop recording** cancels it. Finish injector/bank overrides
  first. Demo and replay cannot produce ECU backups. Current support is
  MODELLO_2568D/11.52 with legacy protocol0, timing scale2560 and the verified
  capability/temperature profile. Other profiles report an error rather than
  producing an incomplete file. Backup does not change ECU settings.
- Petrol and gas have separate charts with matching channel colours and a
  shared time axis. Their vertical scales adjust independently so small
  differences remain visible; read the numbered millisecond axes when comparing.
- Gas data is shown only while the ECU reports gas operation. Off/waiting
  intervals and unavailable channels remain gaps; they are not connected or
  replaced with zero.
- Channel buttons hide/show the same channel on both charts.
- Dashed timeline annotations identify observed fuel changes, verified injector
  actions and fault clearing. They follow the selected time window and paused
  view. Action markers show request times, not cycle-level actuator timestamps.
  A fuel change across a sampling gap is not assigned an invented switch time.
  Closely spaced labels are suppressed to preserve readability.
- The chart-title selector switches between injector timings, pressure,
  temperature and battery voltage. Pressure plots gas pressure above manifold
  alongside manifold pressure; temperature plots reducer/gas readings. Signal
  buttons hide/show lines. The same time window and pause controls apply.
  Unavailable/inactive readings stay gaps, and extrapolated temperatures are
  omitted. Hover values include the fuel mode at that point in time.
- **Checks** opens ECU-reported faults, injector timings and petrol-substitution
  status. The captured ECU profile polls diagnosis every three seconds. Missing
  diagnosis in older/unsupported recordings is explicit; unknown fault bits are
  retained. JSONL retains raw
  diagnostic reads and replay recomputes them. CSV includes timing channels,
  manifold pressure, reducer/gas temperatures and battery voltage, recomputed
  from raw evidence. Unavailable new sensor columns stay empty.
  ECU operating time shows gas/petrol hours and minutes when both counter
  components are available. It is not a computed service-due interval.
- **Checks → Clear faults** appears for reported faults during a live supported
  session. It saves and syncs the diagnosis before issuing any clear, then reads
  status again. **Before clear** reveals the original reported faults and survives
  reopen/export. Active faults may return; clearing does not establish a repair.
  Operating-hour counters are preserved. Demo introduces an injector signal fault
  after ten seconds so this flow can be explored without a vehicle.
- **Checks → Check one injector** selects one ECU channel to run on petrol for
  20 seconds, with immediate **Restore gas**. It requires a live supported ECU,
  running gas timings and no existing override. The acquisition loop verifies
  readback and restores on timeout, fuel change, stop or close. Communication
  failure reports restoration as unverified; it never claims the ECU restored
  itself. JSONL preserves action/readback evidence, including failed actions;
  replay retains those records. CSV contains telemetry rows only. Demo checks
  exercise the same UI without serial I/O. After verified restoration, a compact
  result shows mean RPM and selected-channel petrol/gas times before and during
  the check. It requires continuous fresh override evidence, a steady baseline
  and similar manifold pressure. Missing, short or mismatched intervals produce
  a reason instead of a result. Values are observations, not a mechanical verdict.
  Results use retained chart history and are recomputed from raw data on replay.
  The demo begins at steady idle before its variable-load examples. Read/chart, fuel selection and bank override validation have passed on the
  vehicle. The timed one-injector check remains unvalidated on hardware.
- **Checks → Compare fuels** compares petrol injection times while running on
  petrol versus gas. It finds steady periods at similar RPM and manifold
  pressure in retained history and shows each channel's measured change.
  Use a warm engine at steady load. Missing/stale diagnosis, reported faults,
  selected overrides, cutoff and mismatched/missing channels prevent comparison.
  A result is a measurement, not a mechanical verdict or calibration instruction.
- **Pause view** freezes the charts while recording continues. Drag across a
  chart to zoom into a time interval. **Resume live** returns to the live view.
- **Stop recording** releases the adapter and leaves the data available to
  inspect. **Save** copies either raw JSONL or CSV to Downloads. JSONL includes
  the original packets, timebase, individual receipt times and calibration
  evidence. CSV includes a `simulated` column.
- **Open recording** accepts these JSONL files, CLI monitor output and imported
  Wine captures. Cached engineering values are recomputed from the raw evidence.
  Files up to 64 MB are accepted. Demo data stays labelled after reopening.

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
compiler. Build on the target OS/architecture:

```sh
cd go
python3 scripts/build-gui.py
```

The script installs locked frontend dependencies, checks/types/tests the UI,
builds the embedded assets and compiles a native executable. It also collects
runtime licenses. Output is ignored by Git:

| Platform | Native prerequisite | Output |
| --- | --- | --- |
| macOS | Xcode command-line tools; target macOS 13.3+ | `bin/GasScope.app` (ad-hoc signed) |
| Windows | MinGW-w64 C/C++ toolchain on PATH; WebView2 runtime | `bin/GasScope.exe` |
| Linux | C/C++, pkg-config, GTK3 and WebKitGTK development/runtime libraries | `bin/gasscope` |

On Linux the build script selects WebKitGTK 4.1 when installed, otherwise the
binding's 4.0 dependency. A per-build pkg-config adapter changes the older Go
binding's package name; its native implementation supports both libraries. This
changes no system files. Linux native runtime validation is still outstanding.
Windows native runtime validation also requires a Windows machine; the shared
backend and serial code have been cross-compiled for both platforms.

For a browser-hosted build without native webview dependencies:

```sh
go build -o aeb ./cmd/aeb
./aeb gui --browser
# Or serve only; the printed URL is private to that launch.
./aeb gui --no-open
```

Browser mode runs until Ctrl-C. Closing the native window stops capture and
shuts down its server. A normal build preserves the existing CLI; a native
`-tags desktop` build opens the GUI when launched with no arguments.

Useful development options (not normal mechanic-facing controls):

```sh
./aeb gui --no-open --data-dir /tmp/gasscope-test
./aeb gui --device /dev/ttys012       # explicit adapter omitted by discovery
./aeb gui --demo-history 30m          # fill demo history for rendering stress tests
```

`--data-dir` keeps sessions and exports under that directory for tests. Normal
sessions are automatically stored under `os.UserConfigDir()/GasScope/sessions`:
Library/Application Support on macOS, AppData/Roaming on Windows and the user
config directory on Linux. **Save** creates a separate copy in Downloads and
refuses to overwrite existing files. No recording is automatically deleted.

## Implementation

- `internal/acquisition`: exclusive reader ownership, identification/session
  handshake, timebase, calibration context, packets 1/4/5, and deterministic close.
- `internal/gui`: capture lifecycle, private session files, JSONL/CSV export,
  validated replay, bounded chart history and server-sent events.
- `internal/desktop`: native webview behind `desktop`/cgo build tags, plus a
  browser alternative. `cmd/aeb gui` hosts the same embedded bundle in either.
- `web/src`: the UI and chart presentation; compiled assets are checked in at
  `internal/gui/assets` so `go build` does not require npm.

The server listens only on a random IPv4 loopback port. Each launch has a random
URL path, validates Host and Origin, and loads only its own assets. Slow clients
are disconnected rather than blocking ECU capture; reconnection restores the
retained history. One recording owns the serial port at a time. Read/checksum
errors terminate capture, retain the last good samples and release the port.

Chart history is bounded to 9,000 samples (about 30 minutes at the nominal 5 Hz;
serial transaction time reduces the actual rate). Full raw recordings continue
to disk and exports are not clipped to that history. The app plots only the
selected time window. Sample arrays use shallow Svelte reactivity, channel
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
go test ./...
go test -race ./internal/gui
go vet ./...
CGO_ENABLED=0 go test ./...
cd web && npm run check && npm test
# From go/, after building the CLI:
python3 research/serial_smoke.py /path/to/aeb
python3 research/gui_serial_smoke.py /path/to/aeb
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
  and fuel/action markers on timing and pressure charts. Car testing and Windows/Linux native runtime checks
remain separate validation steps.

## Fuel and bank controls

During live recording, the Fuel tile offers Use petrol / Use gas. The captured
ECU profile uses the recovered AEB momentary handshake, fresh flag reads, ACKs,
control readback and observed fuel mode. An unverified pulse release stops the
session and is reported explicitly. Other flag bits are preserved. Gas operation
still depends on ECU changeover conditions; a request may report waiting.

Checks includes independent Bank1 and Bank2 petrol overrides. Each selects all
available channels in that ECU group, remains active until restored, and is
restored when recording stops or fuel operation changes. Each row has a one-press On/Off switch: On selects petrol for that bank, and
Off restores gas. The individual20-second injector check remains
separate. Fuel switching/fault clearing are disabled while an override is owned.
External masks are refused, not overwritten. These groups do not establish physical
left/right banks or cylinder numbers. Actions survive recording reopen/export.
Supervised car tests passed for fuel selection and each bank override, with
verified restoration. See hardware-validation.md for exact scope and retained evidence.
