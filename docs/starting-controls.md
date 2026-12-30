# Starting controls

Configuration → Setup → **Gas changeover** now offers Acceleration,
Deceleration, **Start on gas** and **Monofuel**, plus the optional **Emergency starts allowed**
input. All edits use the existing complete-file draft, named review, original
backup and verified restore workflow. They configure starting behaviour; none is
an engine-start command. No car operation was performed in this increment.

## Ordinary starting mode

The primary form's `ComboCambioKeyPress` is450f90. Its ordinary indices0/1/2
call native503a10, then clear bool enum0. The verified write branch stops at451072,
before widget refresh. Its three declared items match acceleration, deceleration
and start-on-gas. The read-only/combo boundaries are modelled; native helpers and
all resulting transport calls execute with the transports intercepted.

| Selection | Saved scalar16 (`Accensione-Cambio.GiriPerCambio`) |
| --- | --- |
| Acceleration | RPM with bit0 clear |
| Deceleration | RPM with bit0 set |
| Start on gas | Zero |

Native5039f8 recognises zero as mode2. This is established routing, not a guess
based on an RPM of zero. Native503a10 remembers the previous speed temporarily at
object5b0 when selecting mode2. On return it uses that cache, otherwise the current
nonzero speed, otherwise1600rpm, then applies the requested mode bit. That cache
is not a saved file field. Prado View preserves the current input when toggling
within a draft; editing a freshly read gas-start configuration has no saved RPM,
so it presents the verified1600rpm default for a return to normal changeover.

The native helper writes16 and official state53; the ordinary combo path also
submits unchanged flags3 while clearing the already-clear special enum0 bit.
The ordinary three-mode investigation excluded that special flag; its dedicated
Monofuel investigation now admits the audited profile. Prado View's normal restore
planner writes only changed values, preserving all unrelated settings.

`starting_evidence.py` checks2160 ordinary combo write paths across48 supported
MAP/sensitivity/diagnosis/petrol contexts, including zero/custom initial speeds
and a populated/empty previous-speed cache. The getter, resulting speed/cache,
flag preservation and exact allowed transport records are checked. Native
execution never reaches the application, real GUI, OS or serial transport.

Three complete native core traces cover saved speeds0/1500/1501 at the ordinary
9344/137 baseline. Their395 read descriptors,1784 bindings and774 write layouts
match; only record16's values differ. All553 native component conversions also
match across those three modes, with no observed reads of flag words or the current-speed field.
The compact `starting_profile_evidence.json` and `starting_component_evidence.json`
retain the checks and fingerprints. This is distinct from physical validation.

When Start on gas is selected, the UI hides the inactive changeover RPM, delay,
temperature and warm-start inputs. Their stored values remain untouched. New
edits to inactive delay/temperature are rejected. Existing custom speed/delay
values are not normalized merely to edit an independent allowance. Active RPM
entry retains400..3000 in50rpm steps; changed delay remains0..250 seconds. The
older direct changeover-write API retains its own existing validation; the new
gas-start choice uses the complete backed-up configuration workflow.

## Emergency-start allowance

The primary `EditPartenzeEmergenzaKeyPress` is47b45c, identified by its access to
the primary form's10a8 widget field. It uses engineering scalar213, directly
stored as an unsigned byte in `Accensione-Cambio.Prt0024`. The similarly named
published method557670 belongs to a generic widget path and is not silently
selected instead. The embedded English translation is **Emergency starts allowed**.

The complete primary Enter handler is executed for every value0..255 under all48
ordinary flag contexts:12288 changed-value cases, including fuel-state neighbours.
Input/display widget calls are modelled; the real scalar setter/getter execute.
Only213 and the native official-state update53 are written. A non-Enter key is
inert. Go tests compare all256 submitted/displayed values and preserve every
unrelated file field. A no-op255 request preserves the complete original file.
No special “unlimited” meaning or firmware countdown behaviour is inferred.

Native50799c makes the input editable only when194 is available and byte8 mask1
is set. All ten availability/bit combinations are verified. Positive checksum-valid
213/110/194 reads are present in the retained official capture, and its194 reply
advertises the allowance. `starting_capture_evidence.json` retains only request,
time, shape, hashes and that derived capability bit. A successful read is not
proof that a new write is accepted or that physical starting behaviour is correct.

Live projection requires an exact, current one-byte213 reply matching the file.
Missing or changed allowance data is omitted rather than displayed from a file
default. Missing capability evidence leaves a measured value read-only. Offline
files can be staged. Capability controls form editing eligibility; complete-file
restoration retains the native bulk serializer's existing213 write path whenever
the parameter is freshly available, independently of form visibility. The native
core writes213 even when the form gate is absent; this increment does not add a
new capability restriction to established complete-file restores.

## Monofuel, priming and starting-filter extensions

The [focused Monofuel investigation](monofuel-starting.md) now resolves the fourth
runtime changeover choice (Flag1 mask0x100), all ten parameter controls across
both panels, their native codecs and original complete-file keys. Ordinary Start
on gas remains distinct; the radio pair only switches local panels. All192 native
core profiles and48 component contexts retain their existing layouts.

The retained fitted capture has positive reads for the required parameter
records, with Monofuel currently off. Panel/product/role routing is now resolved
separately from ECU capability. The mode-aware editor and complete verified
restore are implemented offline, with fresh matching flags/clock/parameter gates,
named comparison and original backup/return. Physical validation remains.
The temperature limits use the gas-family codec despite their water-temperature
label; advanced heating's reducer-family codec must not be reused for these fields.

The same investigation identifies78 as the used-start counter reset, separate
from the editable allowance213. That [maintenance action](emergency-start-counter.md) is now implemented in
Diagnostics and remains independent of saved configuration restoration. Injector heating and valve preactivation now
have their own implemented, capability-gated workflows.

## Validation and reproduction

Config tests compare the native allowance domain, three mode/file profiles,
inactive fields, current availability and custom no-op preservation. Demo API
tests stage without writing, compare, load, read back and restore the original
backup. Serial-owner tests prove backup-before-write, reject a post-backup
allowance race, and reject a changed untouched110 word after reconnect. They run
with race detection. Browser checks cover the compact gas-start layout, named
comparison, successful demo loading and re-editing back to the1600rpm default
with the original delay/temperature still present. Vehicle checks are pending.

From the repository root, using the same hash-checked EXE as the other research:

```sh
python research/starting_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/starting-evidence.json
python research/component_defaults.py /path/to/__out_release_S.exe \
  research/autocal_defaults_evidence.json --changeover-profile-audit \
  --output /tmp/starting-components.json
```

For the core audit, generate a synthetic INI with `make_restore_fixture.py`, create
three copies differing only in `Accensione-Cambio.GiriPerCambio` (0/1500/1501), and
run `trace_native_restore.py EXE INI --map-profile-audit --output TRACE` for each.
Pass those three traces to `audit_starting_profiles.py --output REPORT`. It checks
all phases, layouts, bindings and the independently retained component evidence.
No saved vehicle configuration is needed. Unicorn2.1.4 and Capstone5.0.9 are used
only for the isolated native probes.
