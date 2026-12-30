# Calibration settings

Configuration → Calibrate now has a compact Calibration settings disclosure.
Calibration speed, minimum water temperature and default gas injection time come
first. Advanced holds the supported tolerance/offset, K-step and check-count
parameters. Editing disables Start calibration; changing settings does not start
calibration. Saved files can use the same workspace while starting calibration
continues requiring the actual connected session and no outstanding comparison.

The default injection time shows **Varies** for a nonuniform curve. **Set all**
explicitly chooses one time for the eight LPG points; **Keep points** cancels
that replacement. Review names each affected point and its original value. The
CNG column, unselected parameters and vector siblings remain exact. An unchanged
uniform displayed time preserves custom underlying words rather than quantising
those words again.

## Native mappings and domains

| Control | Saved key | Read/write record | Native domain |
| --- | --- | --- | --- |
| EditGiriAutotaratura | AutoTaratura.GiriAutotaratura |150 scalar word |500..3500 rpm, step1 |
| EditTempTaratura | Accensione-Cambio.TemperaturaAutotaratura |144 scalar byte |20..80°C, step1 |
| EditTInjDefault | TInjDefault.TInjDefault{row}_{column} |143,8 rows ×2 words |1..10ms, step0.01; replaces all8 points in selected column |
| EditScartoMinFuoriMin | AutoTaratura.ScartoMinimoTaratura0 |145/0, vector2 words |0.02..1ms, step0.02 |
| EditScartoMinAlMin | AutoTaratura.SpostamentoTaratura |147 scalar word |0..1ms, step0.02 |
| EditSafetyTime | Arricchimento.SafetyTime |122 scalar byte |5..30s, step1 |
| EditDeltaK | AutoTaratura.ParametriAutotaratura0 |151/0, vector3 bytes |1..2, step1 |
| EditNumControlli | AutoTaratura.ParametriAutotaratura1 |151/1 |1..10, step1 |
| EditNumControlliOk | AutoTaratura.ParametriAutotaratura2 |151/2 |1..10, step1 |

The reader/editor keeps the audited ordinary LPG model/profile; CNG/other
injection strategies are not newly admitted. Native enum1 tests Flag1 mask2 to
select the default-time column: LPG0, CNG1. Both native paths are audited; only
LPG is edited under Prado View's existing ordinary profile. The point indices are
not cylinder or bank numbers.

Temperature144 uses the selected **gas-sensor curve**, despite AEB's water-
temperature caption. Native509760/144 calls4f65c0 and507eac/144 calls4f6454. The
widget rounds to an integer with half values toward positive infinity. For
example46°C encodes74 on the default curve, decodes46.5°C and displays47°C.
The UI previews that stored result. Raw-byte sweeps also retain this rounding for
negative custom readings outside the normal editing range.

Tolerance/offset/default-time conversions use the established2560 timer clock
and native nearest tick encoding. Tolerance and offset display at0.02ms precision;
default time displays at0.01ms. Unchanged values preserve their original words.
Reading does not clamp custom values to the widget ranges. Count inputs keep
independent native bounds; no unproven relationship between the two counts is
invented. K step has no inferred percentage unit.

## Isolated execution and fitted read evidence

`research/calibration_setup_evidence.py/.json` verifies original published field
names/offsets, executes actual constructor enum bindings and runs the complete
44dd4c generic Enter handler. The DFM supplies explicit DataIndex0/1/2 for151;
Tag is not mistaken for that index. It covers3001 RPM inputs,61 default-curve
temperature requests,51 offset,26 safety,2 K-step,20 count and602 nozzle-limit
inputs. The complete45bfa4 tolerance event covers50 inputs. The complete4709d8
default-time event covers901 values under each of six LPG/CNG/MAP contexts,
including all eight writes and untouched-column checks. Non-Enter paths are inert.
The real numeric-widget assignment is executed for rounding, not approximated
from its design-time step.

Temperature has additional61-input and256-byte read sweeps under each of the
three native gas curves. Both curve families are initialised explicitly; an
uninitialised global table must not be mistaken for native conversion evidence.
The original executable hash and focused routine fingerprints are retained.
All transport/UI/numeric boundaries are intercepted; no application entrypoint,
imports, OS, serial device or Wine session executes.

`calibration_setup_capture_evidence.py/.json` verifies17 positive profile/parameter
reads, including all eight143 rows, and the canonical unavailable122 response.
The captured134 selector is one byte, which the existing sensor reader supports.
Only request/reply metadata, sizes and payload hashes are published. The fitted
live view omits Safety time; file defaults do not imply live availability.

## Nozzle limits remain a separate product workflow

The two nozzle controls bind enum219, DataIndex2/3, with0..300% integer inputs.
Their codecs are audited above; those words share219 with injector electrical
settings and remain preserved by other editors. They are not extra calibration
UI items in this increment.

The native visibility path439345..439420 additionally requires the product
predicate supplied by432e78. The prior `autocal_nozzle_evidence.json` establishes
its0x20000 selector, c30528 global and **false** installed Resources.dll factory
value. That static call-site evidence is distinct from the numeric execution;
the full application role/string path is not executed by the new harness.
Alternate product/role routing and the nozzle workflow remain research work.
The coverage ledger therefore records these two declarations as partial rather
than inventing a nozzle test or treating record219 availability as eligibility.

## Restore and validation

Live parameters require matching actual replies for their field, flags and sensor
selection. Timing fields also require clock121=2560. Default time requires both
columns of all eight matching rows. Missing/malformed/stale parameters are
omitted individually; if explicitly requested by a target file, their differences
block the complete transaction instead of being silently skipped.

All edits stage a complete file and use the existing fresh comparison, durable
original backup, second preflight, native bulk restore/finalisation and complete
readback. The live calibration-RPM instruction target is reprojected after a
successful load. Tests cover native codec/display tables, quantisation/no-ops,
field domains and JSON validation, named review, original backup return, sibling
preservation, missing dependencies, clock/sensor/unselected-column races, bad ACKs
and corrupted readback. The demo edit/review/load flow is visually checked.
Physical acceptance and calibration behaviour remain in the vehicle checklist.

```sh
python go/research/calibration_setup_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/calibration-setup-evidence.json
python go/research/calibration_setup_capture_evidence.py /path/to/transactions.jsonl \
  --output /tmp/calibration-setup-capture.json
```

The native harness requires the established isolated Unicorn/Capstone environment;
the capture checker uses Python's standard library. OBD remains excluded.
