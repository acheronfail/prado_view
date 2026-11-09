# Configuration workspace

The Configuration tab opens complete native `.ml8` files, reads a configuration through
the existing acquisition owner, and saves a complete compatible copy. Opening a
file works without an ECU connection. Switching tabs keeps the live chart mounted.

The first groups are Vehicle setup and Gas changeover. Unsupported live reads
display **Unavailable** rather than treating the native file serializer's fallback
values as ECU measurements. Demo configurations are synthetic and retain a demo
marker when saved and reopened. Imported files describe saved settings, not a live
ECU. Saving a copy does not apply anything to the ECU. File snapshots remain
read-only; edits require a fresh read in the current ECU or demo session.

Gas changeover now supports staged editing of acceleration/deceleration mode,
400–3000 rpm in 50 rpm steps, and a 0–250 second delay. Edit, review the changed
values, then Apply. Cancel discards the draft. Changes can be applied with the
engine running or stopped. The serial owner independently checks ECU access and
overrides before allowing writes. Demo applies are explicitly simulated.

ECU reads show progress based on completed unique queries in the current read
plan, including supported and explicitly unavailable replies. Cache hits do not
advance it; skipped note queries are removed from the remaining plan. 100% is
reserved for successful document assembly and validation. Apply distinguishes
backing up configuration from verifying changes. Progress events are throttled,
clear on success/error, and cannot update a replacement connection session.

## Recovered display conversions

These mappings were traced in AEB2001N's native C++Builder application (firmware
profile 11.52, MODELLO_2568D). INI names alone are misleading in several cases.

| Display | Native source | Conversion |
| --- | --- | --- |
| LPG / CNG | Record 3, `Generale.Flag1` | Bit 1 set means CNG; clear means LPG |
| Cylinders | Scalar 52, `Arricchimento.TipoIniezione` | Stored value + 1; accepted counts 3, 4, 5, 6, 8 |
| Changeover mode | Scalar 16, `Accensione-Cambio.GiriPerCambio` | Zero: start on gas; odd: deceleration; otherwise acceleration |
| Changeover speed | Scalar 16 | Clear bit 0; remaining word is rpm |
| Petrol-to-gas delay | Scalar 17, `RitardoMinimoCambio` | Seconds, multiplier 1.0 |
| Reducer threshold | Scalar 15, `TemperaturaCambio` | Native default temperature curve; custom/other sensor profiles remain unavailable |

Native engineering dispatcher `0x507eac` confirms scalar 52's increment at
`0x508612`, scalar 16's mask at `0x5083ad`, and scalar 17's multiplier at
`0x5083cf`. Fuel selection tests flag bit 1 at `0x4ffdbe`. The changeover setter
at `0x503a10` confirms the low-bit mode encoding and zero start-on-gas encoding.
The reducer field reads engineering parameter 15 through `0x508238` and the
default curve function `0x4f6454`.

The native widgets limit changeover speed to 400–3000 rpm (50 rpm steps), delay
to 0–250 seconds, and temperature to −40–120°C. Temperature remains read-only
until its inverse conversion and sensor-profile selection are fully verified.

## Verified writes

`research/configuration_writes.py` checks the known executable hash, PE-mapped
two-level dispatch entries, scalar width flags, delay multiplier and dependent
flag handling. Parameter 16's setter at `0x509d64` preserves bit 0 and writes a
word via helper `0x550a1c`. Parameter 17's setter at `0x509de3` divides by 1.0
and writes a byte. Legacy DLL handler `0x419848` emits command `0x12` for words
and `0x11` for bytes; both require an empty checksum-validated acknowledgement.
Examples including checksum: 1600 rpm acceleration `12 10 40 06 68`, 1650 rpm
deceleration `12 10 73 06 9b`, and 30 seconds `11 11 1e 40`.

Both native setters can clear vector53[0] bit7 as a dependent operation through
`0x5052a4`. GasScope refuses that baseline rather than changing an additional
setting whose semantics have not been fully established. Start-on-gas (zero
threshold), fuel type and cylinder count are not writable in this increment.

The acquisition owner reads the complete configuration afresh, compares raw
records16/17 with the draft baseline, checks access level2, zero override172,
vector53, retains engine-state evidence, saves a complete exclusive `.ml8` backup and syncs a
prepared audit event before writing. It repeats guards and baseline reads after
backup. Only changed scalars are written, each followed by exact raw readback;
a complete final read must match before success is returned. Backups are saved
in the configured export folder (Downloads by default).

Cancellation before a write stops it. Cancellation after a sent write still
finishes that write's readback, then skips remaining writes. A lost ACK or
mismatch stops the serial stream; no retry or automatic rollback is attempted.
An interrupted multi-field apply can be partial: the UI requires a new ECU read
before further editing, and durable `configuration_action` evidence preserves
the backup path, intended writes, actual attempts, ACKs and observed readbacks.

## Next increment

Trace the fuel/cylinder handlers' dependent changes and the temperature inverse
before extending Apply. Do not infer a writable record from a file key or a
displayed value. Injector type and ignition mode need additional enum/feature
decoding before being displayed. Vehicle setup remains read-only.

## Validation

Automated coverage checks profile/completeness validation, demo provenance,
unavailable reads, odd/even changeover decoding, session guards, file import and
compatible copy output. A macOS native visual pass verified loading the saved
Prado configuration (6 cylinders, LPG, acceleration, 1600 rpm, 30 s, 30°C), demo
loading/copy saving, and preservation of chart controls across tabs. On
2026-11-09 the user confirmed that all tested configuration writes worked with
the vehicle after removal of the engine-stop restriction. This is user-reported
hardware validation; no additional serial capture was collected for that report.
Stateful transport tests cover backup ordering, stale drafts,
running-engine apply, override/dependent-flag refusals, failed backup, changed settings
during backup, lost ACK, readback mismatch and cancellation after a write. HTTP
tests cover session guards, complete pre-change backup, demo apply and stale
resubmission without requiring telemetry recording. Windows and Linux testing is
deferred.

The native macOS editor was visually checked after the dropdown and review
spacing pass. A demo apply changed mode, speed and delay and refreshed the saved
snapshot; cancelling a subsequent draft retained the applied values. This is
offline validation, not evidence of a successful configuration write to the car.
