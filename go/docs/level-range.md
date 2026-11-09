# Level endpoint capture and FIND

The native MIN/MAX/FIND behaviour and its backend are now recovered and tested
offline. **The guided GUI and final reviewed FIND transaction are not finished.**
The existing level-sensor editor remains available for preset/manual thresholds;
this increment does not claim that MIN/MAX/FIND is ready for vehicle testing.

## Native state and capture

Native18 is a two-byte register: low byte is the empty/MIN reading, high byte the
full/MAX reading. Core mode reads/writes it, but AEB's saved .ml8 format does not
bind it. A complete file backup alone therefore does not preserve these endpoint
measurements. The retained official capture has a positive two-byte18 reply;
`level_range_capture_evidence.json` retains only its hash, time and length.

`level_range_evidence.py/.json` executes complete primary MIN47b764 and MAX47b8c8
handlers with native18 getters/setters, synthetic live cache/connection and
intercepted transport.192 cases cover connection, inactive status, stopped/running
RPM, zero/nonzero readings, preserved neighbour bytes and both buttons. Accepted
captures write **only18 as a word**, without changing manufacturer flags or
issuing preamble/finalisation. MIN/MAX do not calculate or write thresholds.

The native guard requires a connected transport, FlagStatus1 mask0x10 clear, and
nonzero Giri. Published field metadata establishes Giri at object9c, FlagStatus1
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

GasScope's staged calculation returns an error for duplicate points or invalid
endpoints and never clears runtime state by itself. A failure to calculate must
not be shown as a successful calibration. The final owner workflow still needs
to perform and verify the intended18 clear after reviewed threshold loading.
No complete FIND transaction is claimed by the calculation helper alone.

## Backend now implemented

- `config.LevelRange` decodes/encodes the exact two-byte state and replaces one
  endpoint while preserving the other. Positive zero readings remain valid.
- `CalculateLevelThresholds` matches native results/acceptance and can stage the
  four points through the existing level editor's optional `range` request.
  Manual and calculated thresholds cannot be submitted together. Runtime
  endpoints are never invented as saved configuration keys.
- `ReadLevelSensor` exposes references only from a supplied positive18 read;
  an ordinary file/default does not fabricate them. Main inspection has not yet
  been changed to request18 for the GUI.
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
Stopped/inactive/override conditions block writes. Rejected ACK/corrupt readback
fail closed. These are simulated transport tests, not vehicle validation.

## Required next integration

1. Queue reference reads/captures through the existing GUI acquisition owner and
   simulation path. Persist original18 alongside the .ml8 and prepared event;
   never label the file alone as a complete endpoint backup.
2. Show current measured counts and captured empty/full values in a small guided
   panel. Gate capture on fresh native conditions. Preserve ECU endpoints across
   disconnect/restart; do not replace them with ephemeral browser fields.
3. Add explicit calculation/review/load and successful18 clearing, including
   expected-reference race checks, preserved unrelated settings, verification
   after finalisation/reconnect, and failure/cancellation handling. Audit captures
   distinctly from applying fuelling configuration.
4. Visually review the complete workflow and add consolidated physical checks.
   Full-tank recognition and alternate-product lists remain separate work.
