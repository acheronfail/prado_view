# Prado View CLI and development guide

Prado View is a desktop dashboard for a Toyota Land Cruiser Prado with an AEB2001N LPG ECU and OBD-AUS engine adapter. The companion Go CLI supports telemetry and
injector timing analysis. Go 1.25+; native desktop builds use the system webview
and cgo. Serial access and browser mode support macOS, Windows and Linux.
Offline tools and browser mode also build without cgo.

**Experimental: statically reverse-engineered from AEB2001N 8.0.0.33 and
validated against captured official-app traffic from a MODELLO_2568D ECU,
firmware 11.52. Direct Go reads and native macOS live charts were validated on
the vehicle on 2026-11-09; actuator writes remain hardware-unvalidated.**

## Live desktop charts

```sh
python3 scripts/build-gui.py
# On macOS:
open bin/PradoView.app
```

Prado View plots a line for each available injector channel on separate petrol/gas
charts. It includes start/stop, pause/zoom, a cable-free demo, recording-file
review and JSONL/CSV saving. The Svelte/Tailwind/uPlot bundle is embedded in Go;
no frontend server or Node installation is needed by the person running it.
Checks adds ECU faults/operating hours, bounded one-channel petrol substitution,
fault clearing with saved diagnosis, and matched fuel timing comparisons.
Pressure/temperature/battery views share chart controls and event annotations.
See [GUI usage, platform builds and verification](gui.md) and the
[completion audit and open validation gates](validation.md).

## Build and inspect

```sh
go test -timeout 30m ./...
go build -o /tmp/pradoview ./cmd/pradoview
/tmp/pradoview help
/tmp/pradoview ports
/tmp/pradoview inspect "$HOME/Library/Application Support/AEB2001N/wineprefix/drive_c/AEB2001N/ProtoAeb.dll"
/tmp/pradoview catalog --filter TInj
```

## Prado 120 airbag diagnostics

See [Prado SRS snapshot](prado-srs.md) to try one experimental read
with the engine OBD connection idle, either from Prado View or with
`obd-srs --ble OBD-AUS`. Vehicle compatibility is unconfirmed.

## Early Prado engine fuel trims

`obd-trims` is an experimental logger for the Toyota engine ECU using an
ELM327-compatible adapter exposed as a serial port, or OBD-AUS over Bluetooth
Low Energy on macOS and Windows 10/11 with a BLE-capable Bluetooth radio.
Select a serial adapter from `pradoview ports`; its host baud defaults to 38400 and
can be set with `--baud`. On macOS, build Prado View and use its bundled executable
so it has the Bluetooth usage description:

```sh
# macOS OBD-AUS BLE (name or CoreBluetooth peripheral UUID):
bin/PradoView.app/Contents/MacOS/PradoView obd-trims --ble OBD-AUS --count 10 \
  --trace /tmp/prado-obd-wire.jsonl > /tmp/prado-trims.csv

# Serial adapter:
/tmp/pradoview obd-trims --device /dev/cu.usbserial-OBD --count 10 \
  --trace /tmp/prado-obd-wire.jsonl > /tmp/prado-trims.csv
```

On Windows, the desktop OBD dropdown discovers the same FFF0 BLE service;
no virtual COM port is needed. The CLI accepts `--ble OBD-AUS` or the scanned
Bluetooth address, for example `PradoView.exe obd-trims --ble AA:BB:CC:DD:EE:FF`.
Enable Bluetooth in Windows Settings and close phone apps using the adapter.
The Windows backend uses WinRT without requiring cgo; the desktop webview build
still requires cgo. Live adapter validation has been performed on macOS;
Windows discovery/connection needs a hardware smoke test on a Windows PC.

Use `--count 0` to log until Ctrl-C. By default both trims are read each cycle,
loop status roughly every two seconds, and RPM is left to the gas ECU.
Long-term trims and vehicle speed (km/h) are polled about every five seconds.
Engine coolant is polled about every ten seconds. These readings are enabled
by default. Uncheck **Long-term trims, coolant and vehicle speed** before
connecting or pass `--diagnostics=false` to disable them. Each reading retains
its own measurement timestamp.
Only one extra request is sent per trim cycle. **A/C compressor status** is a
separate optional checkbox (CLI: `--compressor=false` disables it). Its
ECU-reported clutch state has a timestamped on/off chart, appears in JSONL and
CSV, and is left unknown when unsupported or stale. Polling targets one second
but shares the query budget with other fields, so observed updates can be
slower. See the [Prado off/on/off validation](../research/obd-ac-20261116/README.md). Use
`--full` to request status, both trims and OBD RPM every cycle for standalone
logging. There is no added pause unless `--interval` is set. CSV rows retain
the trim-cycle time and separate auxiliary-cycle time, plus status bytes in hex
(`02` is closed loop). Unavailable values leave blank cells. UTC timestamps
can be compared with the LPG recording. The requested PIDs are queried sequentially,
so bank readings are not simultaneous; the timestamp marks the start of a cycle.

In the desktop app, the OBD selector scans nearby compatible BLE adapters on
startup. Use its refresh button to scan again, select OBD-AUS, then choose
**Connect OBD** with the ignition on. The selector uses a peripheral UUID on
macOS and a Bluetooth address on Windows to distinguish adapters with the
same name. The sticky header shows separate USB,
OBD and recording indicators; hover for their status. The OBD panel shows the
measured sample rate.
The panel and fuel-trim chart work independently of the AEB USB connection.
Prado View starts recording when either adapter connects. OBD-only charts have
bank toggles, time windows, pause/zoom and retained readings after disconnect.
When a real AEB connection is live, recent OBD samples join the short-term trim
chart and the same JSONL recording, with their own timestamps retained. CSV exports append OBD time,
optional OBD RPM, both trims, fuel-system status and auxiliary time. Samples older than five seconds are
omitted; disconnects stop fresh values appearing. Demo data never acquires real
OBD readings. Allow macOS Bluetooth access when prompted, and disconnect phone
apps using the adapter before connecting PradoView.

The connection uses the [published early-Prado initialization
settings](https://obd2australia.com.au/2004-2006-toyota-prado-working-with-obd2/)
and [ELM327 commands](https://www.elmelectronics.com/wp-content/uploads/2017/01/ELM327DS.pdf)
to request SAE Mode 01 data. Initialization and both trim PIDs were verified
on the Australian 2004 Prado
4.0 V6 four-speed auto on 2026-11-16. See
[hardware evidence and limitations](../research/obd-aus-20261116/README.md).

## Capture and graph

Quit Windows AEB first. Substitute the real adapter path and confirm baud/echo
against the working setup. The captured Wine session used 9600 baud and buffered request echo.
Use `--echo frame` to reproduce that transport behavior; 8N1 is the app setup;
DTR/RTS behavior remains to be verified. The client disables flow control,
requests exclusive access, and restores termios settings on normal close.

```sh
/tmp/pradoview identify --device /dev/cu.usbserial-ADAPTER --baud 9600 --echo frame

# Packets 1 (main), 4 (petrol), 5 (gas); obtain timebase from scalar 121.
# Ctrl-C stops continuous capture. The output is one snapshot per JSON line.
/tmp/pradoview monitor --device /dev/cu.usbserial-ADAPTER --count 0 \
  --interval 200ms --echo frame --trace /tmp/aeb-wire.jsonl > /tmp/aeb-capture.jsonl

# Self-contained HTML; open the resulting file in your browser.
/tmp/pradoview report --input /tmp/aeb-capture.jsonl --output /tmp/aeb-report.html
```

Charts show petrol/gas timing for the app’s **two A–E display groups**, RPM,
pressures, temperatures, battery voltage, channel spread and pulse-width ratios. They include displayed-series/channel toggles, ECU fuel-mode filtering, time-window
selection, hover values, selected-window statistics and CSV export. Raw packet
evidence and individual receipt timestamps are retained in the JSONL capture.

A channel is an app display entry, not a confirmed physical cylinder or engine
bank. JSON retains internal control IDs A–I,L and adds `slot`, `display_group`
and `display_channel`. Internal E means group 2 A; I means group 1 E; L means
group 2 E. The wire order is not alphabetical order within each display group.
Unavailable timing `ffff` becomes `null`; channels absent from a shorter reply
also remain absent. This ECU sends eight slots: A/B/C are available in both
display groups, D is unavailable in both, and both E entries are omitted. The scale is
`raw × timebase / 1,000,000` milliseconds; 2560 is the app's fallback timebase,
not a universal constant. Use `--timebase N` only with an established value;
the capture records that it was an override. A failed automatic timebase read
stops monitoring instead of silently substituting a scale.

Use `monitor --read-calibration` on the captured MODELLO_2568D/11.52 profile
to retain fresh calibration replies and decode temperature, battery and MAP.
It checks ECU identification and reads parameters 3,120,134,194 plus 138/139
when the custom gas curve is enabled. Unsupported conversions stay unavailable
with notes; raw bytes remain in the capture. Reports recompute these values.
A saved decoded INI can also supply MAP calibration (`report --config FILE`). Fuel mode
follows the app's status-byte display logic (inactive/petrol/waiting/gas).
Pulse-width ratios are not air/fuel ratios. Sequential packet readings are not
cycle-by-cycle injector events; the report displays packet skew.

## Other read operations

```sh
/tmp/pradoview read-packet --device /dev/cu.usbserial-ADAPTER --record 4
/tmp/pradoview read-parameter --device /dev/cu.usbserial-ADAPTER --record 121
/tmp/pradoview read-parameter --device /dev/cu.usbserial-ADAPTER --record 20 --vector
/tmp/pradoview read-field --device /dev/cu.usbserial-ADAPTER --name StreamDati.ValorePressione
/tmp/pradoview catalog --filter AutoCalDM
```

The numeric parameter examples demonstrate the API; support depends on ECU
firmware. `--row N` selects a vector element or matrix row; `--column N`
selects a matrix element. `--vector` selects a whole vector or matrix row.
`read-field` uses metadata from the 173 declared scalar/vector/matrix/packet
fields, applies established rational formulas and leaves custom callbacks raw.
It is not an exhaustive catalogue of dynamically created app fields.

`read-record` is a scalar-read compatibility alias. Diagnostic packets use
`read-packet` (`48`), not scalar command `08`. Legacy versions 0/1 and the
version-2 banked parameter layout are implemented; later versions fail closed.

`--echo byte` checks each byte; `--echo frame` checks one whole echoed request;
`--echo none` is for a transport known to suppress echo. `--timeout` bounds
each serial I/O operation (1ms–1m). Any protocol failure ends the command;
no automatic record scans, retries, calibration writes or firmware programming
are implemented. Identification/session-opening requests are transmitted by
live commands. Official AEB hardware traffic was captured and replayed offline; the Go client
has now also read the vehicle directly. See [vehicle validation](hardware-validation.md)
for captures, exact official-display matches and remaining hardware gates.

`--trace PATH` creates a new raw-I/O JSONL file and refuses overwrite. Trace
chunks are I/O boundaries, not packets, and only show this client's traffic.
The `report` command likewise refuses to overwrite an existing file. Shell
redirection of monitor output follows normal shell overwrite behavior.

See [protocol evidence](protocol.md) for binary hashes, native addresses,
wire formats, recovered offsets/scales and remaining research work.

## Saved configuration and captured-session replay

The 2026-11-08 capture and saved configuration are backed up under the ignored
`captures/2026-11-08-prado/` directory. The temporary Wine COM1 mapping was
restored after the session. This is serial API traffic scoped to the adapter,
not a raw USB bus capture. The engine stayed off.

```sh
/tmp/pradoview config --input 'captures/2026-11-08-prado/PRADO 07 4LTR.ml8' \
  --resources "$HOME/Library/Application Support/AEB2001N/wineprefix/drive_c/AEB2001N/Resources.dll"

/tmp/pradoview import-capture --input captures/2026-11-08-prado/serial.71324.jsonl \
  --output /tmp/replayed.jsonl --transactions /tmp/verified.jsonl
/tmp/pradoview report --input /tmp/replayed.jsonl --output /tmp/replayed.html
# Optionally add --config captures/2026-11-08-prado/config-decoded.txt
# to apply the saved external MAP calibration.

/tmp/pradoview read-profile
# Repeats only the 251 distinct reads that succeeded in this session.
# Requires matching identification 0038340b and protocol version 0.
/tmp/pradoview dump --device /dev/cu.usbserial-ADAPTER --baud 9600 --echo frame \
  --trace /tmp/dump-wire.jsonl > /tmp/settings.jsonl
```

`config` reads the original Resources.dll as data to recover this release's
file-format key; it never executes the DLL. It accepts plaintext INI too.
`--decoded NEW.ini` optionally saves a decoded copy, refusing overwrite.
No original configuration is modified. The file reports `MODELLO_2568D` and
`PRADO 07 4LTR`; optional vehicle-description fields contain defaults, so they
must not be treated as verified engine specifications or a cylinder map.

The replay validated 2,165 exchanges with zero rejected envelopes and produced
26 fresh main/petrol/gas packet groups. It preserves negative replies in the
transaction log. AEB's unsupported protocol-version query returns `ca0110db`;
the client now follows the app's legacy version-0 fallback for that exact reply.
The timebase read returned 2560. These are engine-off observations; running
petrol/gas timing comparisons and direct-client hardware verification remain.

`dump` stops on the first failure. It is a profile of this observed ECU/app
session, not every optional screen or firmware feature. Generic read APIs and
the form/native catalogues cover the other established read shapes. The
profile includes neither AEB's configuration-save writes nor unsupported reads.

## Native conversion validation

The offline checker in `research/nativecheck/` executes only the original
EXE's pure arithmetic routines under Wine, with controlled data. The checked-in
fixture covers 5,120 temperature interpolation/cast results and 2,048 battery
and MAP results. Go tests compare all of them. This revealed a truncation-boundary
error that is now fixed with integer-rational temperature interpolation.

The app extrapolates temperatures outside its calibrated ADC range. JSON keeps
that result with an extrapolation flag; the temperature chart excludes it. The
engine-off capture has out-of-range temperature inputs, so those converted
numbers do not establish actual sensor temperatures. Missing context never
silently supplies a default curve or battery factor. These offline comparisons
verify arithmetic, while physical sensor and direct-client checks remain.

## macOS signing and Bluetooth permission

Ad-hoc signatures identify a particular build, so rebuilding can prompt for
Bluetooth permission again. To keep a stable app identity, use the same Apple
signing identity and bundle identifier for successive builds:

```sh
python3 scripts/build-gui.py --sign-identity 'Developer ID Application: Your Name (TEAMID)'
```

Alternatively copy the repository-root `.env.example` to `.env` and set
`APPLE_TEAM_ID` locally. The build selects the unique installed **Developer ID
Application** certificate for that team. If selection is ambiguous, set
`APPLE_SIGN_IDENTITY` to the certificate name or SHA-1 fingerprint instead.
The `.env` file is ignored by Git; never commit account IDs, certificate
fingerprints or personal signing names. The tracked example contains empty
values only.

The explicit flag takes precedence over environment variables, which take
precedence over `.env`. `GASSCOPE_SIGN_IDENTITY` remains supported as an
explicit environment override. Without signing configuration, builds remain
ad-hoc signed and print a reminder. A configured signer that cannot be resolved
or used fails the build rather than silently falling back to ad-hoc signing.
The local file is parsed as data; shell commands and interpolation are never
evaluated.
Local builds disable timestamping; this does not perform notarization or upload
anything to Apple. Changing from an ad-hoc signature to an Apple identity may
require one new permission grant.

See [Apple's designated-requirement guidance](https://developer.apple.com/documentation/technotes/tn3127-inside-code-signing-requirements).
