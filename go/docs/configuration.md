# Current changeover editor

The GUI now stages changeover edits from saved files or fresh ECU reads and uses
the common complete-configuration review/backup/load/readback flow. Its temperature
controls support all21 ordinary sensor combinations. See
[staged changeover setup](changeover-setup.md). The direct scalar API described
below retains its original default-curve contract for compatibility.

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

Saved files can be compared against another file or the live ECU. Loading is
available for the recovered legacy ECU profile using native scalar, vector and
table layouts, comparison, automatic backup, progress and complete readback.
Known unavailable fields remain visible separately; unknown/incompatible changes
block loading. See [configuration-restore.md](configuration-restore.md).

Gas changeover now supports staged editing of acceleration/deceleration mode,
400–3000 rpm in 50 rpm steps, a 0–250 second delay, and a −40–120°C reducer
threshold for the verified default temperature profile. Edit, review the changed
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
to 0–250 seconds, and temperature to −40–120°C. Temperature editing requires
a supported raw scalar15, selector134=0, and no custom-temperature flag in
record3. Missing, custom or unsupported temperature profiles remain read-only.
Other edits preserve the exact existing threshold byte, including values that
would otherwise normalise to a different byte when converted back from Celsius.

## Verified writes

`research/configuration_writes.py` checks the known executable hash, PE-mapped
two-level dispatch entries, scalar width flags, delay multiplier and dependent
flag handling. Parameter 16's setter at `0x509d64` preserves bit 0 and writes a
word via helper `0x550a1c`. Parameter 17's setter at `0x509de3` divides by 1.0
and writes a byte. Legacy DLL handler `0x419848` emits command `0x12` for words
and `0x11` for bytes; both require an empty checksum-validated acknowledgement.
Examples including checksum: 1600 rpm acceleration `12 10 40 06 68`, 1650 rpm
deceleration `12 10 73 06 9b`, and 30 seconds `11 11 1e 40`.

Parameter15's normal-profile setter at `0x509b72` calls inverse `0x4f65c0`,
then writes a byte through the same helper. The inverse uses staged float32
offset/fraction values, interpolates the default ADC table, truncates toward
zero and clips to a byte. The shared `internal/temperature` package holds the
same curve and forward conversion used by telemetry. At 30°C the raw byte is
113 (`11 0f 71 91`); at 31°C it is 110 (`11 0f 6e 8e`).

The server supplies a requested/raw/displayed mapping to the editor. Where an
input does not round-trip exactly (79°C stores/displays 80°C), the editor shows
the stored value and review uses that value. Only explicit temperature changes
write scalar15. Raw baseline and sensor-profile reads are checked again after
the backup; final verification compares exact bytes rather than rounded Celsius.
Older clients may omit temperature while editing speed/delay, preserving it.

These native setters can clear vector53[0] bit7 as a dependent operation through
`0x5052a4`. Prado View refuses that baseline rather than changing an additional
setting whose semantics have not been fully established. Start-on-gas (zero
threshold) and cylinder count can now be restored from a complete reviewed file;
the staged editor remains limited to its verified engineering controls. Fuel-type
changes remain outside the established restore profile. The complete reader now
accepts all21 known ordinary reducer/gas sensor combinations on the existing
ECU0x38/legacy0 profile; unknown/custom selectors remain excluded.

The acquisition owner reads the complete configuration afresh, compares raw
records16/17 and supplied15 with the draft baseline, checks access level2, zero override172,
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

## Further configuration editing

The complete-file loader uses native bulk layouts rather than assuming that
a displayed field has an independent setter. Injector type and ignition mode
need additional enum/feature decoding before exposing dedicated controls. Vehicle
setup remains read-only in the editor; saved file changes use review and restore.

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

Reducer threshold arithmetic was compared against isolated original functions
`0x4f65c0`, `0x4f6454` and `0xad711c` under Wine for 641 quarter-degree inputs.
The fixture in `internal/temperature/testdata/native_inverse.json` contains raw
and displayed results. Existing native forward-conversion comparisons still
cover all sensor curves and ADC bytes. Stateful tests cover temperature-only
frames, preserved raw values, stale thresholds, changed sensor/custom profiles,
lost ACKs and mismatched readbacks. The isolated browser demo verified bounds,
quantisation review and applying 31°C. The user subsequently confirmed the
temperature extension verified; no additional serial capture accompanied that
confirmation.

## Engine setup drafts

Vehicle setup supports ordinary 3/4/5/6/8-cylinder legacy configurations, RPM
input and signal strength. Edits build a complete candidate file and use the
same comparison/backup/readback path as map edits. Cylinder changes also reset
the native injector sequence; review groups the dependent values in an expandable
item. RPM-only changes preserve custom sequences and the separate RPM flag.
The injector selector now stages AEB's complete established preset bundle for
the ordinary LPG profile, with map reset review and verified loading. See [feature-parity.md](feature-parity.md) for evidence and remaining work.

## Injector preset edits

Vehicle setup → Gas injectors → Edit selects one of AEB's30 recovered choices.
Changing type resets the calibration map and injector parameters. Review groups
the larger tables and provides View map; no write occurs until the complete
configuration is loaded. Backups and complete readback are required. The current
type is a no-op. See [injector-setup.md](injector-setup.md) for the native trace
matrix and the explicit pressure/profile limits.

Dedicated gas pressure and temperature editors now reuse staged full-file review
and verified loading. See [pressure-settings.md](pressure-settings.md) and
[temperature-settings.md](temperature-settings.md) for conversions, dependencies
and live capability gates. Temperature capabilities are retained from fresh
record194 reads and are not serialized into AEB files.

Configuration → Corrections adds native-scaled gas pressure and gas/reducer
temperature curves with staged coefficient editing and Before/After views.
See [correction-tables.md](correction-tables.md) for the Over column, preservation
rules and supported profiles.

The Gas temperature card also shows the configured sensor types using AEB
object IDs. [sensor-selection.md](sensor-selection.md) separates the implemented
read-only labels and verified inverse arithmetic from pending compound writes.
