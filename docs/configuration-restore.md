# Complete configuration file loading

Open an AEB `.ml8` file and choose **Compare with ECU**, review the differences,
then **Load into ECU**. **Compare file** works offline. The loader supports the
recovered MODELLO_2568D / firmware 11.52 profile (identification 0038340b,
legacy protocol 0, timebase 2560 and the established capability/temperature
profile). Opening or comparing a file performs no configuration writes.

The same file schema is verified across all eight recovered diagnosis/petrol-mode
Flag2 states and three MAP modes with either extra-injection sensitivity state.
Those configurations can be read and backed up. Petrol-mode changes require
fresh version/capability evidence and complete current settings; the editor
stages native dependent resets. Diagnosis edits preserve petrol modes.
See [petrol operation](petrol-operation.md) for the native compatibility evidence.

The restore planner covers native scalar, indexed, vector and table layouts,
packed notes and vehicle metadata. It patches file-backed elements into fresh
read payloads. It does not copy fault history, operating counters or injector
substitution state from file defaults. The programming date is generated from
the local calendar date, matching native Date 5a89cc -> integer ad711c -> scalar 30.
Unchanged parameters need no write. This restores the requested configuration
without replaying unrelated runtime operations from an AEB traffic recording.

AEB attempts parameters that this ECU explicitly rejects. Known saved fields with
fresh unsupported replies, including absent optional modules retained by newer
AEB file variants, appear under **Not supported by this ECU** and are not sent.
They are not measured zero values. Offline file comparison cannot invent this
availability. Unknown fields, out-of-range raw storage values, conflicting
aliases, incompatible geometry/profile changes and available settings without a
recovered write path block the whole load. No supported subset of a blocked
file is applied. Other firmware/module profiles remain unsupported.

Producer/OS strings, filenames, the host-only `Iniezione.NomeIniettore` label and
momentary fuel-request bits 0x1800 in Flag1 are excluded from ECU differences.
The injector selection itself remains an ECU setting. Packed note space padding
is canonical: an empty native note and 64 trailing spaces represent the same
48 zero bytes. Names, official flags, notes and all unknown keys otherwise remain
part of comparison. Demo files cannot be loaded into a real ECU.

## Owner-side transaction

1. Read the entire configuration afresh and compare it with the reviewed baseline.
2. Validate the complete target and construct every planned payload from those
   reads. Check ECU access, overrides and serial identity.
3. Durably save the complete exclusive `.ml8` backup and prepared action evidence
   before any preamble/write. The action also retains the previous programming date.
4. Read the whole baseline again after backup/sync and repeat the guards.
5. Send native preamble `01 11 00 12`, requiring reply `53 01 01 55`.
6. Write each planned setting and verify exact raw readback. Update the local
   programming date with the captured scalar 30 word operation.
7. Send finalisation `01 12 00 13` -> `53 00 53`, disconnect
   `00 01 01` -> `96 00 96`, wait 2.5 seconds, and reconnect
   `01 00 3a 3b` -> `53 00 53`. The captured version query fallback remains
   `00 25 25` -> `ca 01 10 db`.
8. Verify identification and serial, reread the complete configuration, verify
   every written payload after restart and compare all applicable target fields.
   Refresh calibration used by live charts before resuming polling.

The Configuration progress bar distinguishes backup, baseline checks, loading,
reconnection and final verification. No telemetry recording is required. The
engine-stop restriction remains removed. Backup/audit failure prevents writes;
a lost ACK, mismatch, unexpected status or a parameter disappearing after restart
stops acquisition. There are no retries or automatic rollback. Cancellation stops
between writes; once all writes have acknowledged, finalisation and verification
finish even if the browser leaves. An interrupted load can be partial and keeps
its backup and attempted-write evidence.

`configuration_action` events retain table coordinates, vector/scalar shape,
intended/attempted writes, acknowledgements, raw readbacks and lifecycle flags.
Recording replay validates these against the recovered layouts. Existing scalar
changeover action recordings remain compatible.

## Independent evidence

The hash-checked native serializer 50c138 receives file-load mode 1, followed by
load-to-ECU mode 0x18 from FormFile 4ae46b. `trace_native_restore.py` executes the
pure core in an isolated emulator, intercepting serial calls and retaining file
bindings. `--seed-transactions` initializes dimensions, seeds captured reads,
reloads the file, then traces mode 8. Its clock is synthetic; its output is never
a production write plan. Dynamic components outside the established available
legacy profile are not inferred from synthetic defaults.

On 2026-11-09 AEB successfully loaded a freshly saved, unchanged configuration
with the engine stopped. Private input files are retained in the ignored
`captures/2026-11-09-restore/` directory. AEB exited normally, and COM1 mapping
restoration succeeded. The capture validates 1351 transactions with zero rejected
frames. The 14.746-second bulk phase attempted 639 writes: 233 ACKs and 406 complete
CA/10 unsupported replies. Native loops skip remaining columns after an unsupported
reply; helper counts therefore differ from actual wire counts.

`restore_trace_capture_evidence.json` records 374 exact core frames in order and
902 native file fields matching acknowledged on-wire values, with zero mismatches.
The two runtime trace mismatches are metadata/date; 396 other absent helper calls
are unsupported matrix-loop elisions. The current planner handles metadata and
local programming date explicitly rather than reusing emulated zero values.
The captured scalar 30 value 46335 (ffb4 little-endian) is 2026-11-09 in the native
1899-12-30 date epoch.

Before/after saved files match except `Generale.DescrizAuto`, which AEB changed
when saving under the second name. That exception belongs only to the capture
verifier: production comparison retains vehicle-name changes.

From the repository root, reproduce the value-free summaries:

```sh
go run ./research/check-restore-capture \
  --capture captures/2026-11-09-restore/serial.89488.jsonl \
  --before captures/2026-11-09-restore/before-restore.ml8 \
  --after captures/2026-11-09-restore/after-restore.ml8 \
  --output /tmp/restore-capture-evidence.json

go run ./research/check-restore-plan \
  --capture captures/2026-11-09-restore/serial.89488.jsonl \
  --target captures/2026-11-09-restore/before-restore.ml8 \
  --output /tmp/restore-plan-evidence.json
```

The latter compatibility fixture has 192 differences: 191 unavailable fields,
zero blocked differences and one metadata operation based on an observed read.
It explicitly reports 16 unobserved read queries simulated as unavailable. Those
queries are not claimed as vehicle evidence; real restores use fresh ECU replies.
`verify_restore_trace.py` independently reproduces the 902-field check from a
seeded private trace, parsed transactions and decoded original file.
`build_restore_schema.py` derives the checked-in value-free write layouts.

## Validation and remaining manual check

Synthetic round-trip tests exercise more than 900 file fields across scalar,
vector and table payloads, notes, names, official flags, preserved metadata bits
and module variants. Stateful owner tests cover whole-baseline staleness,
backup ordering/failure, running-engine permission, lifecycle failures, changed
identity, post-restart readback and lost parameter availability. Wire tests use
captured request/response layouts and invalid lifecycle envelopes. HTTP/demo
checks and visual review cover expanded loading, unavailable fields and unknown
settings blocking a load.

AEB's unchanged-file restore is hardware-captured. The new Prado View full restore
has been validated offline; its first end-to-end vehicle load is still a manual
check to perform with a fresh backup and a small reviewed change. Windows/Linux
runtime testing remains deferred.

### Resume the vehicle check

Vehicle availability was deferred on 2026-11-09. The implementation, macOS build,
offline tests and visual checks are ready; do not repeat them solely because the
vehicle test resumes. No further ECU operations have been authorised for now.

1. With AEB closed, connect the cable and power the ECU with the engine stopped.
   Read the ECU and save a new complete baseline backup from this connection.
   Do not reuse the earlier capture's file as the test baseline.
2. Use the already vehicle-verified changeover editor to change the delay by one
   second (decrease it if already at the maximum). Review and apply that change.
3. Open the new baseline backup and compare it with the ECU. Confirm that the
   only applicable difference is restoring the original delay. Load that file
   through the new restore path and observe backup/loading/reconnect/verification.
4. Read and compare again: all applicable settings must match the baseline.
   Retain the automatic backup and restore action evidence, including preamble,
   programming-date write, acknowledgements, finalisation, reconnect and final
   readback. An unexpected difference or error leaves validation incomplete.
5. Disconnect normally. Mark the goal complete only after the actual outcome and
   evidence confirm this round trip; offline or demo success alone is insufficient.

This check does not require changing injector calibration, pressure or table cells.
Windows/Linux manual testing remains outside this goal.

## Indexed injector IDs

AEB reads record148 as a two-byte vector but writes its software ID at index1
and hardware ID at index0, in that order. Native sites `5332d7` and `5333f5`
and captured ACKed frames `12940116bd` / `12940016bc` establish this behaviour.
The file contains only `Iniezione.TipoIniettoreSoftware`; native initialization
copies that value to the hardware ID. A changed file type now plans those indexed
byte writes as one synchronized pair, including a byte already equal to the target.
This ensures verification after restart covers both IDs. An unproven whole-vector
write is not permitted. Other unrepresented bytes remain preserved.

Each scalar write verifies its byte in the full vector reply, and verification
after restart checks both hardware and software. Recording evidence retains the
actual vector reads and validates each indexed write against its byte. Demo
restores update individual bytes rather than replacing the read vector with a
one-byte response. Simulated tests cover backup-before-write, both immediate and
after-restart hardware mismatches, exact native framing and recording validation.
This enables loading an injector type as part of a complete reviewed AEB file.
It is separate from generating AEB's complete injector preset on type selection,
which also resets maps and electrical/timing parameters and remains in progress.

### Pre-injection temperature component

The complete-file planner additionally supports
`PRERISCALDAMENTO_ADVANCED.TemperaturaGas11` when record241/index11 is available
as a fresh two-byte scalar. It encodes the engineering value with the configured
reducer curve, enforces0..40°C and requires representable component file readback.
The indexed-word frame layout is independently captured (`13f10b8d009c` for20°C
on the default curve); that ECU returned unsupported, so availability and physical
write validation are not inferred from the frame alone. The normal exclusive
backup, baseline checks, finalisation/restart, complete comparison and exact raw
readback apply. Other optional components remain governed by their existing gates.
