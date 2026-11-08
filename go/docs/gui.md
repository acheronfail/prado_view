# GasScope desktop GUI

GasScope is a local, read-only injector timing recorder. The Svelte/Tailwind UI
and uPlot charts are compiled into the Go executable. The native window uses
WKWebView on macOS, WebView2 on Windows and WebKitGTK on Linux. No Wine, Node.js,
network account, CDN or bundled Chromium is needed to run the finished app.

## Run

On this Mac, open `go/bin/GasScope.app` from the repository root. Choose
**Try the demo** to explore without a cable. To use the ECU, close the official
AEB app, select **Vehicle ECU** and the USB adapter, then **Start recording**.

- Petrol and gas have separate charts with matching channel colours and a
  shared time axis. Their vertical scales adjust independently so small
  differences remain visible; read the numbered millisecond axes when comparing.
- Gas data is shown only while the ECU reports gas operation. Off/waiting
  intervals and unavailable channels remain gaps; they are not connected or
  replaced with zero.
- Channel buttons hide/show the same channel on both charts.
- **Pause view** freezes the charts while recording continues. Drag across a
  chart to zoom into a time interval. **Resume live** returns to the live view.
- **Stop recording** releases the adapter and leaves the data available to
  inspect. **Save** copies either raw JSONL or CSV to Downloads. JSONL includes
  the original packets, timebase, individual receipt times and calibration
  evidence. CSV includes a `simulated` column.
- **Open recording** accepts these JSONL files, CLI monitor output and imported
  Wine captures. Cached engineering values are recomputed from the raw evidence.
  Files up to 64 MB are accepted. Demo data stays labelled after reopening.

The six active entries on the captured ECU are 1A/1B/1C and 2A/2B/2C. These are
**app display groups**, not established physical cylinder numbers or engine
banks. No firing order or vehicle wiring map has been assumed. The chart can
also display the other recovered channels when an ECU supplies them.

The current ECU's identification, timing scale and calibration profile are
supported. Independent Go-to-car validation is still pending. Read-only serial
requests still require an available, powered ECU; identification and polling do
not start the engine or enable gas. No injector-disable, calibration-write,
error-clear or firmware operations are exposed.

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
and recording file chooser. Car testing and Windows/Linux native runtime checks
remain separate validation steps.
