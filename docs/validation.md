# Completion audit

The goal has remaining external validation gates. Direct Go reads/live macOS
charts have now been exercised on the vehicle; actuator operations remain
hardware-unvalidated. See hardware-validation.md for the first direct session.
The requested progress commit is fae1ef0; later work remains uncommitted.

## Requirements and evidence

| Requirement | Current evidence | Status / limitation |
| --- | --- | --- |
| Determine implementation language and recover protocol | Native PE/DFM extraction, absent CLR metadata, EXE/DLL hashes and method addresses in protocol.md; reproducible research scripts | Native C++Builder/VCL, not C#; recovered wire operations implemented |
| Recover timing record IDs | Native diagnosis handlers and captured official-app packet exchanges; protocol fixed-frame tests | Main1, petrol4, gas5 via command48 |
| Recover timing scale | Native arithmetic, captured scalar121=2560, telemetry decoding tests | uint16LE × timebase /1e6 ms; ffff unavailable; absent slots remain missing |
| Recover cylinder mapping | DFM names/Tag/positions, native control handlers and actual packet lengths | Wire A–I,L to app groups recovered; physical cylinder wiring remains unknown |
| Reimplement relevant reads in a top-level Go module | go.mod; Client.ReadParameter/ReadPacket; fixed legacy/v2 vectors, serial_smoke.py, CLI commands | Scalar/vector/element/matrix operations implemented; 173 DFM fields and 321 direct native helper call sites inventoried; seven runtime counts deliberately remain unresolved |
| Match the actual ECU's read profile | 2165 captured checksum-valid official-app exchanges, read-profile, calibration Context and conditional diagnosis reads; gui_serial_smoke.py | Direct Go session now validated1019 snapshots; official screenshot fixture matches24 displayed values; see hardware-validation.md |
| Cross-platform embedded GUI | Svelte/Tailwind/uPlot assets embedded in Go; native Mac build/signature; native Windows amd64 build with Scoop Zig 0.16.0 and WebView2 | Windows demo charts, recording, native file picker, JSONL replay and clean shutdown checked on 2026-11-11; Linux native runtime and Windows live serial hardware remain unverified |
| Realtime petrol/gas charts with a line per available cylinder channel | Chart.svelte/chartData.ts; six available channels on this profile; demo and PTY samples; visual artifacts | Implemented; ECU labels used until physical mapping is established |
| Keep charts simple and usable | Shared window/pause/zoom/toggles, compact and desktop visual passes, bounded chart history | Implemented; browser drag zoom/live resume verified; no claim of native drag automation proof |
| Record, replay and export diagnostic evidence | Controller tests for full recordings beyond retained chart history, simulated provenance, raw recomputation, action records, JSONL/CSV; PTY end-to-end smoke | Implemented; CSV contains telemetry rows, JSONL retains action evidence |
| Inspect faults, injector input evidence and operating time | Diagnosis native method evidence and captured fixtures; malformed/unknown-bit tests; Checks visual passes | Implemented; faults are ECU reports, not independent mechanical diagnoses |
| Perform a bounded one-channel petrol substitution check | Typed mask write fixtures, native capability predicate fixture, Session lifecycle/race tests, owner queue, readback, expiry/close cleanup, demo HTTP and visual tests | Implemented offline; real ECU writes still unvalidated; restoration is explicitly unverified after link loss |
| Show a compact before/during RPM/timing result for an injector check | injector_result.go; exact-mean, rejection, sequential-diagnosis, endpoint/session, raw-replay and demo tests; compact table visual proof | Implemented for continuous confirmed intervals at similar manifold pressure; measured means, not a mechanical verdict |
| Compare petrol timings across fuel operation | comparison.go, matched/unmatched/transient/fault/stale-data tests, demo/replay visual proof | Implemented; engineering selection filters are not manufacturer pass/fail limits; first running-car comparison retained; still-warming intervals are provisional, not a fully warm diagnosis |
| Inspect pressure, temperature and supply | Native conversion fixtures, metric data tests, raw-recomputed CSV and four chart visual passes | Implemented; unsupported/extrapolated values omitted; no independent sensor verification |
| Correlate fuel/action events with traces | chartEvents tests; canvas annotations; timing/pressure browser visual proof | Implemented; action request timestamps and observed transitions, not cycle-level timing; no fabricated transitions over gaps |
| Clear faults while preserving diagnosis | Native clear handler and enum/vtable evidence, fixed command fixtures, pre-write durable save, failure/race/controller/replay tests, demo visual proof | Implemented offline; before/after raw evidence retained; actual car clear not validated |
| Keep hours reset separate from fault clearing | Native handlers use different records; fault-clear tests compare unchanged counters | Implemented; operating-hour resets are not exposed |
| Configuration backup | Existing saved Wine configuration decoder and captured read-profile dump | No restore-ready backup claim. Completeness/file compatibility gate from troubleshooting.md is not established; this conditional feature remains unavailable |

## Open work

1. Read/chart vehicle gate completed on2026-11-09: engine-off, petrol/waiting,
   gas and warm gas captures; numerical comparison with official AEB. Further
   fully warm matched fuel comparisons remain useful for vehicle diagnosis.
2. Validate one-channel selection and verified restoration on the actual ECU,
   and fault clearing only when deliberately requested with diagnosis saved.
   Offline tests cannot prove applied ECU state or restoration after cable loss.
3. Establish the harness-to-physical-cylinder map from wiring evidence or a
   supervised per-channel check. The saved ECU configuration does not establish
   that vehicle-specific wiring map.
Windows native runtime testing was added on 2026-11-11: the app opened in
WebView2, plotted demo telemetry, recorded a session and reopened its JSONL
through the Windows file picker. Closing the window ended the process. No
serial adapter was attached, so COM-port hardware communication remains an open
gate. Linux amd64 native build, WebKitGTK launch and clean SIGINT shutdown were
checked on TUXEDO OS (Debian base) on 2026-11-11. The browser demo and both PTY
serial smoke scripts passed; the Linux serial transport now restores terminal
settings on close. Physical USB/ECU communication and native file-picker
interaction remain unverified. See gui.md for dependencies and details.

Hardware was disconnected after the direct Go/official-app validation. No Go
maintenance writes have been sent. Do not reconnect merely to repeat offline work.
The initial read/chart milestone is validated. The revised application goal adds
fuel switching, independent bank overrides, letter/prime labels, byte-compatible
complete configuration export and a native macOS application menu. Configuration
serialization and the menu were unfinished at that milestone. Windows offline
runtime testing and Linux startup/PTY checks have since been added as described above.

## Verification policy

The acquisition/protocol/telemetry/controller layers passed focused race tests
after actuator/fault-clear changes. The final fault-clear native app passed the
existing PTY read/record/replay regression and signature verification. Frontend
annotation tests and type checks passed after the chart changes. Visual artifacts
include gui-injector-check-demo.jpg, gui-fault-clear-demo.jpg and
gui-event-timeline-demo.jpg and gui-injector-result-demo.jpg. Re-run the changed layer when making the next change;
do not repeat the original 7168-case native conversion experiment or the complete
visual matrix unless its evidence is invalidated by a relevant change.
