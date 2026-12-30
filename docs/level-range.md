# Level endpoint capture and FIND

The native MIN/MAX/FIND behaviour is recovered and implemented offline, including
owner-queued capture, a compact guided GUI, durable endpoint backup, calculated
threshold review, verified loading and the final reference clear. Vehicle
validation remains pending; [full-tank recognition](full-tank-recognition.md) is
implemented separately with its own capability gate.

## Native state and capture

Native18 is a two-byte register: low byte is the empty/MIN reading, high byte the
full/MAX reading. Core mode reads/writes it, but AEB's saved .ml8 format does not
bind it. A complete file backup alone therefore does not preserve these endpoint
measurements. The retained official capture has a positive two-byte18 reply;
`level_range_capture_evidence.json` retains only its hash, time and length.

`level_range_evidence.py/.json` executes complete primary MIN47b764 and MAX47b8c8
handlers with native18 getters/setters, synthetic live cache/connection and
intercepted transport.192 cases cover connection, gas-on status, stopped/running
RPM, zero/nonzero readings, preserved neighbour bytes and both buttons. Accepted
captures write **only18 as a word**, without changing manufacturer flags or
issuing preamble/finalisation. MIN/MAX do not calculate or write thresholds.

The native guard requires a connected transport, FlagStatus1 mask0x10 clear, and
nonzero Giri (engine running with gas off, normally petrol). There is no added
requirement for status bit0x80: the guard follows the native mask. Published field metadata establishes Giri at object9c, FlagStatus1
at164 and Livello at168. Live packet offsets are0(two-byte RPM),11(status) and13
(level). Native packet GetInt/ttNone is executed over every unsigned-byte input;
it returns integer sensor counts, including0. The leftover voltage callback in
DFM metadata is not a reason to apply a5/255 scale to this integer capture path.
These measurements are not percentages or a validated fuel-volume estimate.

## FIND calculation and a native edge case

FIND47ba2c gets both endpoints from18. For a non-inverted selector, empty must be
less than full and points are empty plus rounded1/5,2/5,3/5,4/5 of the span. For an
inverted selector, empty must be greater than full; the same span produces
Reserve/1/4/2/4/3/4 points in descending order from the full endpoint. Native
5c5190 rounds to nearest. Positive integer fifths never have a half tie, so Go's
`(numerator+2)/5` reproduces this domain without floating-point ambiguity.

The probe executes FIND, native rounding, the complete Confirm450d54 handler and
threshold setters, with finalisation recorded at its boundary.528 cases cover
all255 spans in both directions plus translated/equal/reversed endpoints. A
small span produces duplicate points: Confirm rejects these, but FIND still
clears18 afterwards. Invalid endpoint direction returns before the clear. On a
successful native path, four indexed37 writes are followed by18=0; Confirm's
finalisation precedes that clear.

Prado View's staged calculation returns an error for duplicate points or invalid
endpoints and never clears runtime state by itself. A failure to calculate must
not be shown as a successful calibration. The owner performs and verifies the intended18 clear only after reviewed
threshold loading, finalisation, reconnect and complete file verification. It then
reads the complete configuration again. Changed references, mismatched settings
or uncertain writes prevent success and invalidate a write-attempted session.

## Backend now implemented

- `config.LevelRange` decodes/encodes the exact two-byte state and replaces one
  endpoint while preserving the other. Positive zero readings remain valid.
- `CalculateLevelThresholds` matches native results/acceptance and can stage the
  four points through the existing level editor's optional `range` request.
  Manual and calculated thresholds cannot be submitted together. Runtime
  endpoints are never invented as saved configuration keys.
- `ReadLevelSensor` exposes references only from a supplied positive18 read;
  an ordinary file/default does not fabricate them. Main inspection requests18
  only for supported custom sensors; canonical unavailable replies hide capture.
- `Session.ReadLevelReferences` distinguishes canonical unavailable from a
  corrupt stream. Cancelled reads before I/O leave the session usable.
- `Session.CaptureLevelRange` owns a verified capture transaction. It requires a
  known custom sensor, expected file/reference baseline, fresh native running/
  status conditions and ordinary access/override guards. Before any write, its
  caller must durably preserve the full file **and** original18 read/prepared
  action evidence. It rechecks the complete file, references, sensor capability,
  ECU serial, native conditions and stable selected reading after backup. One
  word write preserves the opposite endpoint and is immediately read back.
  Uncertain ACK/readback invalidates the session; there is no automatic retry.

Tests cover both endpoints (including captured0), original runtime evidence in
backup callbacks, no-op captures, unavailable/malformed data, cancellation,
backup failure and races in references, configuration, serial or live readings.
Stopped/gas-on/override conditions block writes. Rejected ACK/corrupt readback
fail closed. These are simulated transport tests, not vehicle validation.

## Integrated workflow and backup

The Gas level card offers **Calibrate level** for connected, supported custom
sensors with a positive18 read. It shows fresh raw counts, stored Empty/Full
readings and one capture button for each endpoint. Capture requires the native
running/gas-off conditions; the owner obtains its own fresh sample rather than
trusting browser values. Measurements stay in the ECU across sessions. Both-zero
references display as cleared; a single positive zero remains an actual count.

**Calculate thresholds** stages the four points and opens the existing review.
The review also explicitly lists the intended Empty/full readings clear. A
level-specific load rejects unrelated target changes and stale references before
writing. Matching file thresholds still permit the verified runtime clear; the
ordinary file loader continues to reject no-op file loads. Browser cancellation
after acknowledged writes does not skip finalisation or verification.

Every endpoint mutation and calculated load saves the original `.ml8` plus
`<backup>.ml8.level.json`, durably written before the prepared audit is synced and
any ECU write starts. The sidecar contains a version, UTC time, configuration
basename/SHA256, original endpoints, ECU serial hex (real connections) and
simulation marker. Keep these files together: AEB's `.ml8` alone omits18. This
sidecar is preservation evidence, not an automatic endpoint restore command.

Transport and HTTP/demo tests cover capture/review/load/clear, unchanged file
thresholds, post-backup races, changed references after reconnect, rejected clear,
corrupt clear/settings, linked backups and action replay. The GUI was visually
checked through capture, calculated review and successful simulated load with
cleared endpoints. Physical empty/full calibration and full-tank recognition
remain separate vehicle checks; no fuel volume or gauge accuracy is inferred offline.
