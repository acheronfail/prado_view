# Advanced injector heating investigation

Advanced heating is a separate firmware workflow, not a different label for
legacy219/231 pulse settings. The retained fitted capture does not advertise it.
This increment establishes native component conversions and dynamic bounds;
it does not yet add an advanced editor or authorize an ECU write.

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
the default reducer curve and reads back as2°C. A future editor must preview the
stored value and preserve an unchanged raw reading, rather than silently
re-encoding it from a rounded display.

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
remain1.0/1.6bar. This result does not admit that other profile to GasScope.
The following factory reload54f524 is an intercepted boundary in this harness;
its full state changes are not asserted here. Setup skipped by mode/guard keeps
the prior declaration/defaults. A live editor therefore needs positive current
record74 and timer-clock evidence, established setup applicability and a valid
word-sized result, rather than assuming the setup always ran.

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
GUI runs. Numeric component transport/commit8ca2c4/8ca470 and the complete widget
KeyPress path are not executed by this evidence. The original DFM metadata,
code ranges and code hashes are retained in the report.

## Remaining implementation

Use the existing Injector heating card, selecting the correct parameter family
from fresh capability evidence. Establish the actual component commit and indexed
word transport, then extend named comparison, original backup and verified
readback to241 indices0/1/3/4. Index11 already has a validated complete-file
restore path. Require positive matching readings for every edited value and
recheck capabilities/limits after backup. Keep legacy and advanced targets
separate, preserve all inactive/sibling settings and reject mixed unrelated
typed targets. Add ordinary-mode simulation, failed ACK, disappearing capability,
changed-limit and corrupt-sibling tests before exposing the controls.

Reproduce from the Go module's directory:

```sh
python research/native_exports.py /path/to/__out_release_S.exe \
  --match '@TValueEditEx@KeyPress'
python research/advanced_heating_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/advanced-heating.json
```
