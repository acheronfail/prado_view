# Temperature sensor selection

Current status: Configuration → Temperature now provides a staged sensor editor
for all21 established ordinary combinations. Canonical restore integration,
backup, hidden raw dependencies and complete readback are implemented and tested
offline. Physical validation remains pending. Earlier gate descriptions below
record research checkpoints; the final integration section supersedes them.

Prado View now displays configured reducer and gas sensor names in the existing
Gas temperature card. Values come from file selector134 or actual available live
selector evidence. They describe ECU configuration, not physical sensor detection.
Unknown IDs remain unresolved. The lookup model is shared with live/replayed
telemetry so the name and selected conversion curve cannot use different IDs.
For ordinary gas profiles, an unrecognized gas selector now leaves gas temperature
unavailable with a conversion note; a known reducer still converts independently.
Custom gas curves retain the existing separate records138/139 path.

## Recovered object IDs

AEB's constructor adds object IDs to combo items. DFM item positions are not the
encoding. Reducer object-ID assignments are at44206f..4421fe; gas assignments are
at442476..4424f9. Both handlers read the selected item's object, not its index.

| Reducer label | ID | Established ECU0x38 curve |
| --- | --- | --- |
| 1k Landi | 1 | reducer1 |
| 2k Atiker | 6 | reducer6 |
| 2k2 Bosch | 2 | reducer2_38 |
| 4k7 Aeb | 0 | default |
| 8k5 Tartarini | 3 | reducer3 |
| 10k Fujicura | 4 | reducer4 |
| 10k Sensata | 5 | reducer5 |

Gas choices are2k2→1,4k7→0,10k→2, using gas1/default/gas2 respectively.
Reducer occupies selector134 bits0..4; gas occupies bits5..7. Codes outside this
established ordinary set are not assigned a plausible default by the model.
The complete configuration reader now accepts these21 established ordinary
combinations on the existing ECU0x38/legacy0 capability profile. Unknown and custom
selectors remain excluded. Changing selector134 during a restore is still gated;
read support does not authorize changing the fitted sensor.

## Native inverse evidence

`research/sensor_selection_evidence.py` verifies721 quarter-degree inputs from
−40 through140°C for each of nine established curves, executing both native
inverse helpers4f6364 and4f65c0. Both helpers agree on all6,489 resulting ADCs:
12,978 native calls total. Each helper uses the independently recovered ADC table.
This adds inverse evidence to the earlier all-ADC forward-conversion checks.
The script checks selector masks/constructor assignments, extracts DFM names and
fingerprints the parent change routines. No EXE entrypoint, GUI, imports, OS or
serial routine executes. x87 control0x1272 explicitly selects53-bit arithmetic.

```sh
python research/sensor_selection_evidence.py /path/to/__out_release_S.exe \
  --output research/sensor_selection_evidence.json \
  --model-output internal/temperature/sensor_profiles.json
```

The fixture covers arithmetic; it does not execute a complete sensor transition
or establish hardware behaviour. Go tests compare every ADC result and resolve
all21 ordinary reducer/gas combinations. Unknown codes, unavailable evidence and
live/file selector mismatches are tested separately. Current supported-profile
limits and editors remain unchanged.

## Work required before exposing writes

Reducer handler45b198 delegates to503b50, gas/engine-temperature handler45b26c to
503d68. These are compound changes. They save engineering values under the old
curve, install the selected curve, then re-encode thresholds and axes through the
native setters. Reducer change includes four diagnosis thresholds, the gas-table
axis and nine starting/changeover temperature references, plus enum/component
settings. Gas change also preserves additional six- and nine-point arrays and
two temperature references. The parent routines also contain TAebNumber/component dispatches. The sensor
trace now executes complete conversion wrappers, while serial orchestration
remains modeled separately.

Next execute complete parent transitions from synthetic complete baselines,
intercept every write and map each parameter-backed dependency to its saved-file
field. Verify aliases, availability and unsupported optional modules. Only then
extend the full reader/restore profile gates and selected-curve editors, stage the
complete candidate and verify a restore through simulated ECU peers.

One relevant quantisation case: reducer1's inverse encodes−40°C asADC255; its
forward integer conversion is−38°C. The full transition must account for this
before assuming that the default profile's−40°C off sentinel remains representable.
This arithmetic result alone does not establish ECU fallback behaviour.

Vehicle write validation remains on the [consolidated checklist](vehicle-test-checklist.md).

## Compound parent traces — recovered offline

`trace_sensor_change.py` now reaches both native parent return boundaries. It uses
the tracked serializer bindings, generated synthetic defaults and the captured
capability bytes. It executes core getters/setters and native conversion callbacks.
Curve installation is explicitly modeled from the independently checked ADC tables.
The two known VCL component dispatches are modeled and reported separately; their
serial orchestration is not claimed as verified. Every core serial call is
intercepted with success, so availability/error handling still needs its own model.

`build_sensor_change_evidence.py` runs all21 ordinary source selectors against
seven reducer and three gas targets:210 transitions. The baseline has varied
thresholds and axes so changes are observable. It contains no vehicle calibration.
The output is `sensor_change_matrix_evidence.json`; the independent schema audit
is `sensor_change_audit.json`.

| Parent | Core records observed | Component dependencies |
| --- | --- | --- |
| Reducer503b50 | 134,117,53,81,92,47 | PreInj_temperaturaGas, indexed word241/11 |
| Gas503d68 | 134,15,195,144,102,53,81,42,158,104 | RifTempRitardoCambio, six-byte vector261 |

Reducer changes re-encode `TemperaturaMotoreCambio`, diagnosis indices2/3,
`RifMot` and starting references `Prt00180..188`. The pre-injection component at
object228 is `PreInj_temperaturaGas`: its native551170/551144 callbacks use the
reducer curve. Its complete8c8ddc getter applies Precision2 after the callback;
the8c8650 setter clamps the engineering value to0..40 before conversion. A 20°C component value changes fromADC141 to88 for reducer code2,
while the engineering value remains20°C. A planner comparing only file text
could miss this raw dependency.

Gas changes re-encode `TemperaturaCambio`, diagnosis indices0/1, `Rif`, gas-hot and
autocalibration thresholds, the emulation temperature reference, two additional
temperature references and the optional six-point changeover-delay axis. Follow
these native dependencies rather than inferring the selected curve from an English
field label. In this ordinary profile, standard record15 follows the gas curve,
while engine-temperature record117 follows the reducer curve.

### Unresolved legacy record158 overlap

The gas parent also calls helper5069d0, which reads/writes a nine-point temperature
axis at object1ae4. It sends nine unsigned indexed bytes to record158, including
0 at index0 and255 at index8. No serialized field for that buffer is established.
The complete native serializer instead stores record158 as twelve signed bank
corrections, `Iniezione.CorrSecondaBancata0..11`, at object2684. The captured bulk
restore acknowledged that record, so it cannot be dismissed as unavailable on
this ECU. Mapping the legacy axis writes by record ID alone could change bank trims.

The audit proves the buffer/count/signedness mismatch against the tracked schema
and parent traces. Its cause and active UI/connection conditions remain unresolved;
this is not yet a claim that AEB alters bank trims during an actual sensor change.
Sensor writes remain gated. Next follow that path and the optional component
orchestration, or establish a configuration-based migration with independently
verified preservation of bank corrections and complete readback. The remaining
pressure, transient, diagnostic and capability work can continue independently.

Same-selector native cases also re-encode settings; a production editor should
retain no-op drafts rather than introduce those quantisation changes merely by
selecting the current sensor.

From the Go directory, using the isolated research Python environment:

```sh
python research/build_sensor_change_evidence.py /path/to/__out_release_S.exe \
  --output research/sensor_change_matrix_evidence.json
python research/audit_sensor_change_evidence.py \
  --output research/sensor_change_audit.json
```

The builder generates its synthetic inputs and binds to
`research/config_schema_evidence.json`; temporary discovery files are not required.
At this trace checkpoint, selector0 read/restore gates were retained. The later
read-only profile extension below supersedes the reader restriction. No sensor write was
sent to a vehicle during this work.

## Raw dependency migration — implemented and checked offline

`Curve.Celsius` now preserves the full fractional native forward result rather
than the integer display conversion. All256 ADC values on all nine curves agree
bit-for-bit with both native helpers under the explicitly selected53-bit x87
mode (2,304 reference values,4,608 native calls). `EncodeCelsius` retains the
native float32 setter staging. Existing display conversions and control bounds
are unchanged.

The private `sensorRawChanges` prerequisite now stages the established core
serialized dependencies. Tests compare its complete change set against the
210-case parent matrix, excluding only the separately identified optional
component vector261. On actual sensor changes this includes native rounding of
axes and starting references and the four diagnosis thresholds; choosing the
current sensor produces an empty change set. Inputs are not mutated, unknown
selectors or incomplete dependencies fail, and bank corrections are preserved.

This helper is not exposed as a file editor or ECU command. Component-backed arithmetic and selected-curve component serialization are now
implemented separately, as described below. It still needs live restore-planner
integration and resolution of the legacy record158 discrepancy before a complete
sensor migration can be reviewed and loaded. Sensor-changing restore gates remain in place. No vehicle was
connected for this increment.

## Component dependencies and file serialization — implemented offline

`sensorComponentChanges` retains raw before/after dependencies for available
pre-injection word241/11 and the six-byte gas changeover-delay axis261. It reports
unavailable records rather than treating saved defaults as measured ECU values.
Malformed successful payloads fail. No-op selections preserve bytes, and baseline
buffers are copied. Results are private arithmetic plans, not protocol commands;
legacy0 still cannot address record261.

The pre-injection component does **not** simply pass the unrounded forward value
to its inverse callback. Native GetDouble/GetData uses8c8ddc, which applies the
component's Precision2 (two-degree increments). SetDouble/SetData uses8c8650,
which clamps the value to its0..40 engineering bounds before encoding. The parent
trace was corrected to execute both complete converters. Its original20°C source
cases retained the same results, but that baseline alone could not distinguish
the missing precision/bounds steps.

An additional441 native converter cases cover all49 reducer curve pairs with nine
raw word samples each, including0,88,100,141,142,155,247,256 and65535. Go tests check
the intermediate engineering temperature and the final ADC. The shared fractional
converter also matches seven extra word-valued forward samples on each curve.
Native gas-parent callbacks supply the independent six-point axis expectations.

The component file reader now converts an available pre-injection temperature
using a freshly read selector134 and its reducer curve. Unknown, malformed or
unavailable selectors fail rather than silently choosing the default curve. An
unavailable pre-injection component retains its native file default. Its final
precision and `%g` formatting are shared with standard component formatting.
The default curve matches all65,536 entries of the pre-existing native file
conversion evidence, including extrapolation. Tests also exercise selected-curve
reads independently of the full configuration reader.

The complete reader now supports the established ordinary selectors, as described
below. Sensor-changing restores remain gated. Next integrate these dependencies
into a complete file-based migration and its review/restore/readback path.
Component serial dispatch and live availability remain separate from converter
evidence.

## Canonical file loading and complete read support

`research/sensor_restore_evidence.py` now executes the native core full-file
loader on generated defaults for all21 ordinary selectors. Twelve varied signed
bank corrections (-6..5) make any axis overwrite visible. Every case writes
selector134 before the single signed twelve-byte record158 vector at5362ca, using
buffer2684. No unsigned indexed record158 axis writes occur. The retained evidence
is `sensor_restore_evidence.json`; components, serial calls and actual ECU effects
remain outside that trace. Curve installation is explicitly modeled from the
independently verified tables using `trace_native_restore.py --sensor-curves`.

This establishes a canonical configuration-file route that does not depend on the
legacy sensor-handler axis. It does not explain or claim to fix AEB's original
GUI behaviour. Prado View's existing canonical bank-vector planner agrees with this
layout on every profile and preserves all neighbouring signed trims in tests.
A sensor migration must retain this canonical vector, not invoke the ambiguous
nine-point routine.

`ReadNativeFields` now accepts all21 known ordinary selectors on the existing
identity, capability and legacy-protocol profile. The shared selector parser
rejects unknown codes, high-byte/custom combinations and malformed/unavailable
payloads. Full-document tests use native component-conversion evidence to verify
selected-curve pre-injection file values, all twelve signed bank corrections and
a single cached selector shared by native/component assembly. Ordinary raw fields
retain the existing serializer schema and availability handling.

This is complete configuration **read** support for those profiles. Selected-curve
editors and changing selector134 during a restore are still gated. Tests explicitly
prove that reading a profile does not enable a sensor-changing restore. The next
step is staging the complete canonical candidate and integrating its raw component
dependencies, backup, ordered writes and full readback before exposing selectors.

## Complete file drafts and pre-injection restore

`EditSensorSetup` now stages a complete ordered file for one ordinary reducer or
gas sensor change. It combines the established core dependencies with the optional
six-point changeover-delay axis and pre-injection component conversion. It uses
saved-file values explicitly, performs no ECU I/O and does not treat these values
as evidence of live availability. All twelve signed bank corrections are required
and preserved exactly. A same-selector request returns identical file bytes;
malformed dependencies, unknown profiles and incomplete output fail.

Complete file change sets agree with all210 native parent cases, including the
six-point axis. Tests use varied signed bank trims and compare every changed file
key, not just the selector. Sensor-changing restores remain blocked: the owner
must still integrate raw component dependencies when the engineering-valued file
text is unchanged and retain canonical bank-vector verification.

Pre-injection241/11 is now independently supported by complete configuration
restore when a fresh successful two-byte read establishes its availability.
Encoding uses the selected reducer curve,0..40°C bounds and exact file readback
representability. A changed target must round-trip through native component
precision; otherwise review blocks it. The planner checks the fresh raw baseline,
writes an indexed word and verifies exact bytes through the existing backup,
finalise, reconnect and complete-readback lifecycle. Unknown component rows and
other component transformations remain gated.

The earlier AEB bulk-load capture contains frame `13f10b8d009c` for the default
20°C value (word141 at record241/index11). The captured ECU rejected this optional
component; the frame establishes the command layout, not hardware support or an
acknowledged write. Simulated tests cover an available component on all21 ordinary
profiles, exact captured framing, stale/malformed baseline rejection, unavailable
components, numeric file spelling and unrepresentable targets. Acquisition tests
prove backup-before-write, full restart/readback, recording audit decoding and
failure when the component value changes or disappears after restart. The tests
retain the user's existing running-engine policy.

The configuration UI does not yet expose sensor selection. This component restore
increment is reachable through complete-file comparison/loading when available;
there is no standalone pre-injection editor. Vehicle validation remains pending.

## Canonical restore and UI integration — current

Configuration → Temperature → Edit sensors now stages either or both ordinary
sensor choices in AEB's constructor order. Review, Save copy and loading reuse the
existing configuration flow. Both changes execute reducer then gas, matching the
separate native handlers. Cancel and unchanged selections do not write.

The restore planner accepts established source/target sensor profiles only with
fresh word-valued selector134, a complete available twelve-byte bank vector158,
and explicit pre-injection component availability evidence. An available extended
axis261 fails because legacy0 cannot address it. Unknown/custom selectors and
capability-flag changes remain excluded. Every sensor restore reasserts the signed
canonical bank vector, even if unchanged, and verifies it after restart. It never
replays the legacy nine-point indexed axis.

A reducer change plans available pre-injection241/11 from the fresh raw baseline
and target engineering value even when the file text is identical. The review
includes that raw dependency. A gas-only change does not unnecessarily quantise
an unrelated pre-injection raw value. Components load after the native core phase.
Existing backup, post-backup baseline checks, finalisation/reconnect, complete file
comparison and exact payload checks apply to all these operations.

The review describes thresholds/axes in native Celsius units. Preserved
engineering values are grouped in an expandable section; actual quantisation
changes remain in the main table. For example, the established reducer1
−40°C→ADC255→−38°C case is not hidden as a preserved temperature. This exposes
representability without claiming unverified firmware off-sentinel behaviour.

Go tests exercise all210 transition plans through full simulated export/readback,
canonical bank ordering and hidden dependencies. Owner tests reject a selector
change during backup, bank corruption after restart and a pre-injection raw-value
mismatch. HTTP/demo tests cover both sensor choices, no-write staging, comparison,
backup/load and return to baseline. Demo calibration context is refreshed after
verified loading without mutating previously retained context objects. A visual
pass confirmed the compact editor, grouped review and successful simulated load.

The specialized default-curve temperature-limit and injector-preset editors have
not yet been extended to all selected curves. Their own profile gates remain;
ordinary read/restore support does not authorize those independent transformations.
Vehicle testing and firmware-specific off-sentinel behaviour remain outstanding.


The subsequent temperature-limit increment now supports the low/high controls on
all21 established curves. It retains capability/diagnosis visibility and accounts
for reducer1's unrepresentable Off action explicitly. The separate changeover,
injector-preset and correction-workspace profile extensions remain independent;
see [temperature-settings.md](temperature-settings.md).


The correction workspace now also supports the21 selected curves. Both chart
headers match all10,752 native getter cases, with fresh axis/coefficient evidence,
preserved Over/sentinels and selected-curve coefficient review/load/readback.
The separate changeover-temperature and injector-preset extensions remain pending.


The staged changeover-temperature editor now also supports all21 ordinary sensor
combinations. It uses the native gas-curve branch and the shared full-file review,
backup and readback path, with483 complete native dispatcher cases. The legacy
short-write API retains its original default-profile contract. See
[changeover-setup.md](changeover-setup.md).
