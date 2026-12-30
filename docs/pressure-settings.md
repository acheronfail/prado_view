# Differential pressure settings

This increment exposes the ordinary MODELLO_2568D signed-word pressure curve,
with normalized Flag1 0x2480 and Flag2 0x89. Other profiles and byte corrections
remain excluded. No serial connection is needed for the offline evidence.

AEB's `EditBassaPressioneKeyPress` handler at47b524 rebuilds the entire15-point
curve when low pressure changes. It retains working pressure from axis index11.
`EditBassaPressione` has precision0.005 bar; constructor434c00 installs limits
from object2770/2778, initialized to0.4/2.0 by the native defaults. Prado View also
requires low<working and a strictly increasing resulting stored axis.

For low pressure L and working pressure N (bar), the native upper endpoint is
`U = (N - 0.95) * 1.176470588235294 + 1.1`. Indices0/11/14 are L/N/U;
intermediate points use linear interpolation on each side of index11. Each
correction is `(1 - sqrt(P/N))*125` percent, clipped to±99.9 percent.
Setter506394 truncates P×1000 to record123 unsigned words. Setter50622c truncates
correction×100 to record124 signed words. Corrections use the unquantized P,
not the stored millibar axis. Do not round or recompute from the truncated axis.
The scalar low threshold is therefore not an independent ECU parameter.

Saved fields are `PressioneDifferenziale.RifPressDiff0..14` and
`CoeffPressDiff0..14`. Complete-file restoration already supports both whole
vectors; a staged threshold change reuses that path, including a fresh current
comparison, complete backup, restart and complete readback. Review alone never
writes. Unchanged thresholds preserve a custom curve. Working pressure is editable through the native grid-axis path described below. Individual correction values can now be
staged from the [Corrections workspace](correction-tables.md); this preserves
the axis rather than regenerating it.

Reproduce the synthetic native fixture with Unicorn2.1.4/Capstone5.0.9:

```sh
python research/pressure_settings_evidence.py /path/to/__out_release_S.exe \
  --output research/pressure_settings_evidence.json
```

Only arithmetic47b5cf..47b70c and explicitly whitelisted pure setters/helpers
execute. All serial calls are intercepted; entrypoints, GUI and imports never
execute. The EXE fingerprint and routine fingerprints are retained alongside18
synthetic cases. x87 control0x1272 explicitly selects53-bit arithmetic. Go tests
compare all15 axis and correction words with each case. This does not establish
vehicle behaviour or different sensor/profile modes. Vehicle cases are retained
in [vehicle-test-checklist.md](vehicle-test-checklist.md).

## Working pressure

AEB's grid double-click handler458f7c/458fe0 edits axis index11. Its validation
at4591c0 requires the requested bar value to lie strictly between indices10 and12;
setter506394 truncates bar×1000 into record123/index11. This changes neither the
other axis points nor any correction coefficient. Prado View additionally rejects a
stored value that collapses onto a neighbour after truncation. An unchanged input
preserves the existing raw value and the complete file.

Configuration → Gas pressure → Edit pressures stages either setting. Working
pressure is constrained by its current neighbours, with a stored-value preview
when binary floating-point truncation changes the requested millibar. A combined
edit applies working pressure first, then runs the low-threshold curve handler.
The review retains both primary pressure changes and groups the remaining curve
changes. Working-only plans write vector123; vector124 stays untouched.

`research/working_pressure_evidence.py` records941 isolated native grid cases,
including boundary rejection,27 millibar truncations and preservation of custom
coefficients. Go tests compare the complete draft against those cases, enforce
the post-truncation neighbour guard, verify combined-edit ordering and reject
stale raw capability/curve evidence. HTTP/demo tests exercise review, durable
backup and complete readback. These establish offline behaviour; vehicle
validation remains pending in the consolidated checklist.

## MAP-presence investigation

AEB's `CheckMapNotPresentClick`4892ac does not write an independent boolean.
It calls the real flag setter500058 twice, updating `Generale.Flag1` through
record3. The two relevant masks are0x2000 (enum13) and0x10 (enum14):

| MAP absent checkbox | Pressure calibration120 elements4/5 | Resulting mode bits |
| --- | --- | --- |
| Checked | Any | Both clear |
| Unchecked | Exactly35 and826 | 0x2000 set,0x10 clear |
| Unchecked | Any other pair | 0x10 set,0x2000 clear |

The factory-pair check uses native503844 indexed calibration getters, not ECU
identity bytes or a guessed sensor name. All other Flag1 bits and all of Flag2
are preserved. The handler itself writes record3 twice and can clear manufacturer
metadata53; it preserves the complete pressure calibration and other settings.
An internal bookkeeping byte37e0 also changes. No physical meaning for that byte
is needed in the client. The following refresh48936c is not executed by this
audit; its direct-call inventory contains no established ECU setter, while virtual
UI callbacks remain outside the evidence.

`research/map_presence_evidence.py` hash-checks the installed executable, executes
the native handler and both setters with only its checkbox getter modelled, and
intercepts every transport call. The retained96 cases cover both diagnosis states,
all initial mode-bit combinations, varied sibling flags and factory/near-factory
calibration pairs. Changes outside flags, manufacturer metadata and byte37e0 fail
the audit. No native entrypoint, window, imports, OS or serial operation runs.

The current ordinary Flag1 value9344/0x2480 uses the factory-pair mode. Native
checkbox transitions also produce1152/0x0480 (absent) or1168/0x0490 (other pair).
`trace_native_restore.py --map-profile-audit` followed by `audit_map_profiles.py`
compares all three values with Flag2 either137 or129, using otherwise identical
public synthetic files. Across all six profiles,395 core read descriptors,
1784 file bindings and774 write layouts match; only record3's flag values differ.
The retained summary is `research/map_profile_evidence.json`.

This is core-layout evidence, not a claim about component callbacks, firmware or
vehicle behaviour. Read transport replies are modelled success while preserving
seeded values; the metadata-width probe remains unresolved. Prado View's current
profile support is now integrated as described below. Firmware and vehicle
behaviour remain separate validation requirements.

## MAP control and complete profile support

Configuration → Gas pressure → Edit pressures includes “MAP sensor fitted” when
both record3 and the entire six-word pressure calibration120 are available and
match the assembled file exactly. An unavailable calibration hides only this
control. File editing can use stored values, but review still requires fresh ECU
evidence. Enabling chooses the native mode using the actual calibration pair;
disabling clears both mode bits. An unchanged input preserves the complete file,
including an existing custom mode. Unknown flags and the dual-bit combination
remain unsupported.

`component_defaults.py --map-profile-audit` executes the native module0 component
encode/decode wrappers in all six MAP/diagnosis contexts with fixed DFM/factory
metadata and the default sensor curve. All553 entries match, and memory hooks
observe no reads of the flag words. The summary is `map_component_evidence.json`.
Together with the core audit, this establishes the three known MAP modes for the
ordinary complete reader. Go tests additionally compare complete files on all21
known temperature selectors in every mode and diagnosis state (126 combinations),
including selected-curve headings and component temperatures.

The shared review shows MAP sensor as Fitted/Not fitted, then uses the existing
exclusive owner, complete backup, post-backup comparison, ordered writes,
finalisation/reconnect and whole-file plus raw-payload verification. Pressure
calibration is never rewritten by this control. Missing or changed calibration
blocks loading, including a calibration change after the automatic backup. A
post-restart calibration mismatch fails the complete verification even though120
was not a planned write. Restore plans preserve the ECU's current observed fuel
bits0x1800 when writing record3; file-saved petrol/gas state is never applied.

Engine setup, maps, correction tables, diagnostics and transient settings retain
support on these read profiles. Injector preset resets retain their independently
proven original MAP mode: other modes keep the fitted injector name visible but
have no preset choices. This prevents broader read support from silently widening
an unrelated write capability. Temperature selectors/custom sensors and other
ECU/protocol checks remain independent.

HTTP/demo tests cover combined MAP/pressure drafts, named review, no write during
staging, complete load/readback, original backup and return to baseline. Exclusive
owner tests cover the successful native-shaped sequence, post-backup calibration
races and unrelated final calibration corruption. Visual review confirmed the
single checkbox and Fitted/Not fitted comparison, then both simulated loads.
Physical validation is pending in the consolidated vehicle checklist.

## Low rail pressure without MAP

AEB stores twelve independent low rail-pressure thresholds in unsigned-word
vector189, fields `Accensione-Cambio.Prt00190` through `Prt001911`. Getter505dd0
divides by1000 bar; setter505e0c clamps to0..12 bar and truncates bar×1000 using
53-bit arithmetic. Prado View rejects out-of-range requests instead of silently
clamping. Existing unedited raw values remain unchanged.

DrawGridRailLowPressDrawCell4895bc obtains its read-only petrol timing headings
from501c64: the twelve timing words in55, scaled by2560/1e6 ms. The editor489c58
skips row0 and invokes505e0c for row1; Enter489e58 uses the same editor. Editing
a threshold preserves all timing words and every other threshold.

The original PanelMapNotPresent refresh48936c also has a personalization gate
through432b30; the installed product selector does not establish unconditional
panel visibility. Prado View exposes its tab only for the verified MAP-absent
profile and complete matching live3/120/121/55/189 evidence, including timing
scale2560 and twelve increasing headings. Saved defaults alone do not establish
ECU support. File views can inspect stored supported-profile values.

`research/rail_pressure_evidence.py` hash-checks the installed executable and
executes isolated native setters/getters with synthetic inputs and all transport
intercepted. The retained compact `rail_pressure_evidence.json` contains13,137
cases across all twelve indices, three MAP modes, two diagnosis states, bounds,
truncation and a full millibar sweep, plus twelve timing headings. It establishes
native arithmetic and field bindings, not product availability or vehicle
behaviour. Go/frontend tests compare the native cases. Owner tests verify
vector189 before date finalization, pre-write timing-race rejection and fatal
readback corruption; HTTP/demo tests cover review, backup, load and restoration.
Physical validation remains pending in the consolidated checklist.

## Pressure sensor presets

The [pressure-sensor setup](pressure-sensor-setup.md) now stages the installed
AEB013/AEB025/AEB5P5 presets with their calibration, MAP mode and reducer-curve
dependencies. Review, original backup and complete verified restore are implemented
offline. Custom differential/external MAP calibration and the Standard MAP reset are
now implemented in that editor. Other personalisations and physical validation
remain separate work.
