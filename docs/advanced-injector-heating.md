# Advanced injector heating investigation

Advanced heating is a separate firmware workflow, not a different label for
legacy219/231 pulse settings. The retained fitted capture does not advertise it.
The existing Injector heating card now selects the advanced editor from fresh
capability evidence. Native conversions, commit routing and dynamic limits are
verified offline; physical validation remains pending.

## Fields and units

All five `TValueEditEx` controls bind `TAebNumber` components in `StreamDati`.
The installed EXE exports the widget methods, so their addresses can be resolved
by `research/native_exports.py` rather than guessed from repeated strings.
`SetNumber`8dac10 binds the component at widget offset2f4. `KeyPress`8da1a8
reads its limits and supports optional measure-unit conversion. The peak widget
has no measure-unit conversion; its `us` suffix is a label.

| Control | Component | Record241 index | Stored file key in PRERISCALDAMENTO_ADVANCED | Engineering domain/conversion |
| --- | --- | ---: | --- | --- |
| RiscTempoPicco | PreInj_tempoPicco | 0 | TempoPicco0 | Microseconds, raw integer; maximum changes at factory setup |
| RiscTempoMantenimento | PreInj_tempoMantenimento | 1 | TempoMantenimento1 | 0..20ms, raw is engineering value ×1000 |
| RiscTempGas | PreInj_temperaturaGas | 11 | TemperaturaGas11 | 0..40°C; selected **reducer** curve, rounded to 2°C steps for readback/file |
| RiscTempinjBenzMin | PreInj_tempoBenzMin | 3 | TempoinjBenzMinimo3 | 2..20ms, raw ×1000; readback rounds to0.1ms |
| RiscPressGasMax | PreInj_pressGasMax | 4 | PressioneGasMax4 | Ordinary0..1.6bar, raw ×1000; readback rounds to0.1bar |

The term `Precision` in native component metadata means a rounding increment,
not decimal places. For example a requested temperature1°C encodes raw192 with
the default reducer curve and reads back as2°C. The editor accepts representable2°C choices and preserves an unchanged raw
reading rather than re-encoding it from a rounded display.

The numeric enable threshold `EditTempRiscaldamentoAdvanced` remains distinct:
its constructor binds231/0, and its later runtime domain is−20..50°C. The earlier
legacy investigation already proves this shared threshold mapping. It must not
be confused with the separate241/11 gas-temperature field above.

## Dynamic limits

The declaration `ValueMax=5` for peak duration is not the final runtime limit.
Native54919f..549264 runs its setup when mode has mask0x60 and the object's
3d1 guard is clear. It clears the peak default, reads **record74 index0** through
50905c, rounds that engineering duration to0.01ms with5c5190, multiplies by1000,
then applies the result using the real maximum setter8c945c. Record74's source
is `Arricchimento.TempoMaxCorrente`; its conversion depends on timer clock121.
At clock2560, ticks1000 produces a2560µs peak maximum. Other clocks and ticks
produce other limits. There is no universal5000µs bound for an editor.

In the same setup, Flag1 bit0x02 selects a pressure default of2.2bar and maximum
2.6bar. That flag lies outside the current ordinary profile, whose default/max
remain1.0/1.6bar. This result does not admit that other profile to PradoView.
The following factory reload54f524 is an intercepted boundary in this harness;
its full state changes are not asserted here. Setup skipped by mode/guard keeps
the prior declaration/defaults. Prado View reads positive current74 and121, checks both timing words against the
source file, requires the established2560 timebase and computes the injector
limit directly. Its editor enforces both that limit and unsigned-word width;
it does not depend on AEB having refreshed its host component metadata.

## Capability and proof

The complete437a8f..437aa7 UI decision sets advanced-panel visibility from cached
194 **byte10 mask0x02**. All256 byte values execute in the isolated harness.
Fresh record availability and exact shape must be checked separately in the
client; this UI slice alone does not prove them. The ordinary heating checkbox
uses its independently established194 byte6 mask1.

`research/advanced_heating_evidence.py` verifies:

- 378 runtime-bound contexts: three timer clocks, nine timing words, both
  pressure flag contexts, six setup modes and the active-mode object guard.
- 5811 native engineering/raw/readback cases through8c8650 and8c8ddc, including
  out-of-range clamping. Peak conversion uses an explicitly synthetic5000µs
  limit; this is a test input, not a universal ECU limit.
- All256 advanced-panel capability byte values.

The default reducer curve is fixed during this conversion sweep. Existing
sensor-migration and component-restore investigations establish the other
selected curves; the complete advanced editor still needs its own integration
coverage with those selections. No application entrypoint, OS, real serial or
GUI runs. The complete widget KeyPress path is not executed by the conversion harness;
its Enter branch delegates to AcquireValue, covered separately below. The original DFM metadata,
code ranges and code hashes are retained in the report.

## Native commit and implemented transaction

`advanced_heating_write_evidence.py` executes the complete widget AcquireValue
8d9f8c through native TAebNumber.SetData8ca2c4, SetDataInEcu8ca470, descriptor
8c84d4, the default validation callback and conversion methods. The original
component VMT is copied into isolated memory; only the established custom
conversion ABI shims are substituted. All five components have no declared
validation/change events. The160 contexts cover four values per field, both
connection states, both acknowledgement outcomes and the loading guard. The
same-unit conversion branch executes for temperature and pressure. Text parsing,
resource/exception scaffolding, subscriber notification, connection/lock and
transport are explicit modelled boundaries. No real device or native OS runs.

A connected commit emits one indexed descriptor0x2f1, the declared row and one
word. This maps to the existing legacy body13/f1/index/low/high, the same layout
already captured for241/11. Only rows0/1/3/4/11 are admitted to the restore
allowlist. A failed ACK leaves the component cache unchanged. An offline native
commit returns true after updating only its local cache; that is **not** evidence
of an ECU write. Prado View requires the serial ACK and complete raw readback.

`HeatingEdit.advanced` selects named fields; unknown fields, invalid steps,
non-finite numbers, excessive peaks and mixed legacy/advanced pulse targets fail
before writing. The unchanged displayed value preserves its original raw word.
Readback formatting uses the same schema and custom tables as complete export.
The UI selects advanced parameters only when194 byte10 mask02 is positive;
legacy pulse controls remain on legacy firmware. The shared231 threshold keeps
its independently proven−20..50°C editor in either family.

Typed review requires matching positive source words for all five parameters,
positive121/74 and the heating/advanced capability bits. It validates the entire
target against the recomputed draft and repeats fresh checks after the original
backup. Complete file restoration additionally supports the four new engineering
fields, with matching positive indexed words and exact stored-precision checks.
It keeps its existing raw-file semantics separate from the typed editor's
dynamic peak gate, so returning a saved original does not rerun an injector
preset or normalize unrelated fields. Existing241/11 sensor migration remains
independent. Unrepresented241 indices are never addressed; core/legacy pulse
siblings survive unchanged.

The editor fits in the existing card's Heating parameters disclosure. Integration
tests cover stateless HTTP staging, named review, mixed-target rejection, full
load and original backup return. Serial tests cover a disappearing capability,
changed74 limit after backup, bad ACK and corruption of untouched219 data. The
ordinary default demo stays legacy; a separate synthetic advanced profile powers
the tests and visual pass. No support is inferred for the retained fitted ECU.

Reproduce from the Go module's directory:

```sh
python research/native_exports.py /path/to/__out_release_S.exe \
  --match '@TValueEditEx@KeyPress'
python research/advanced_heating_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/advanced-heating.json
```

```sh
python research/advanced_heating_write_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/advanced-heating-write.json
go test ./internal/config ./internal/acquisition ./internal/gui -run TestAdvancedHeating
```
