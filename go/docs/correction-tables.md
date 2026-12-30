# Correction workspace

Configuration → Corrections displays gas pressure, gas temperature and reducer
temperature curves, plus Low rail pressure when MAP is configured absent and its
complete table is available. Only actual available live tables are projected; opening an
AEB file uses its stored values. Missing, unsupported or malformed temperature
axes do not become measured zero curves. All21 established ordinary reducer/gas
sensor combinations are supported on the existing ECU0x38/legacy0 profile;
unknown/custom selectors remain excluded.

| Table | Axis record | Coefficient record | Display scale |
| --- | --- | --- | --- |
| Differential gas pressure | 123, 15 unsigned words | 124, 15 signed words | Axis /1000 bar; coefficient /100 percent |
| Gas temperature | 92, 10 bytes | 93, 9 bytes | Selected reducer curve through native505ff8; coefficient minus100 percent |
| Reducer temperature | 42, 10 bytes | 43, 9 bytes | Selected gas curve through native5060ec; coefficient minus100 percent |
| Low rail pressure (MAP absent) | 55, 12 unsigned timing words; scale121 | 189, 12 unsigned pressure words | Timing ×2560/1e6 ms; threshold /1000 bar |

Temperature columns follow AEB's stored indices8..1, then0. Index0 is the
**Over** correction, confirmed by native draw handler458545 and LANG_MAIN entry293
`LABELOLTRE` / `Over`. It is not a numeric0°C knot. The graph represents it as a
dashed categorical tail after the highest numeric knot. The table retains its
exact value. Axis0=0 and axis9=255 are preserved sentinels. Axis headings use the
native forward interpolation, then add0.5 and truncate, retaining fractions until
that final operation. This differs from truncating telemetry first, particularly
for negative temperatures and duplicate-ADC midpoint cases.

Temperature coefficient setters505ed8/505f70 take displayed percent plus100 and
clip the unsigned stored value to200. Prado View accepts whole −100..100 percent
edits. Pressure setter50622c truncates displayed percent×100; the ordinary signed
word mode clips to±99.9 percent. Prado View validates that range before staging;
review shows the actual stored value. Existing out-of-range/custom values are
preserved when unselected, rather than being silently normalized.

Edit corrections enables coefficients and supported numeric axis headings. Changes update the chart as a draft.
Cancel performs no write. Review creates a complete candidate and reuses fresh
comparison, complete automatic backup, native bulk loading and complete readback.
Only selected entries change; the plan writes the corresponding whole vectors,
retaining unedited siblings, threshold settings and other tables.
Before/After switches display each file's own axes and values; it does not pair
unrelated knots when saved axes differ. Small changes remain visible in the main
review; regenerated pressure tables remain grouped with View corrections.

Pressure-axis editing is described below; working pressure is also editable in
the Gas pressure card. Temperature-axis editing is described below. Manifold-pressure
corrections remain pending. Sensor selection is implemented in the Temperature
card. No sensor selection or capability
profile is changed by editing these coefficients.

## Native evidence

`research/correction_tables_evidence.py` hash-checks the EXE, reads LANG_MAIN and
executes only native setters/getters with every transport call intercepted. It
retains54 temperature coefficient cases,9 pressure cases and512 temperature-axis
cases (all256 raw bytes through each getter). Native serial records, indices,
widths and signedness are asserted. No entrypoint, GUI, imports, OS or serial code
executes; all inputs are synthetic. Explicit x87 control0x1272 selects53-bit
arithmetic. The output is `research/correction_tables_evidence.json`.

```sh
python research/correction_tables_evidence.py /path/to/__out_release_S.exe \
  --output research/correction_tables_evidence.json
```

Go tests compare conversions with every native case and cover orientation,
Over/sentinel handling, invalid/duplicate edits, unavailable reads, preserved
siblings and single-vector plans. HTTP/demo tests exercise all three tables,
including zero-valued edits, comparison, no mutation during staging, loading,
readback and original backup. The UI was visually checked for ordinary and Over
edits, Before/After and demo restore. Actual vehicle validation is pending in the
[consolidated checklist](vehicle-test-checklist.md).

## Sensor-selection investigation

AEB's reducer selector handler45b198 delegates to503b50; the gas/engine-temperature
selector45b26c delegates to503d68. Both modify record134 at object20e8: reducer
selection occupies the low5 bits, gas selection the high3 bits. They preserve the
other selector and call504030 to install curves, then re-encode dependent
engineering settings through their native setters. A direct record134 write would
omit those dependencies. Constructor object IDs are now recovered separately in
[sensor-selection.md](sensor-selection.md). Sensor changes still require complete
dependent-write traces and new-profile readback before exposing the selector. The current complete reader's
selector0 compatibility gate remains intact.


## Selected-curve axes

`--all-sensors` adds the21 ordinary selector combinations to the isolated native
header-getter sweep. The retained `correction_sensor_axes_evidence.json` contains
10,752 axis cases: every raw byte through both getters on every profile. The
existing54 coefficient-scale and9 pressure checks remain unchanged. No component
or firmware capability is inferred from saved defaults.

```sh
python research/correction_tables_evidence.py /path/to/__out_release_S.exe \
  --all-sensors --output research/correction_sensor_axes_evidence.json
```

The chart titles and table bindings match AEB: RifMot/92 uses its reducer forward
helper, while Rif/42 uses its gas helper. Do not choose a curve from the chart's
English title alone. Each heading preserves the full selected-curve interpolation
until the native+0.5/truncation step, including negative values and duplicate ADCs.

Fresh live projection checks selector/flag evidence plus every axis/coefficient
byte against the assembled document. Stale or malformed tables are withheld. The
sentinels, eight increasing numeric headings and categorical Over value retain
the existing validation. Coefficient edits preserve axes and unrelated vectors.

Tests compare all10,752 native headings, then exercise both complete coefficient
plans on all21 sensor profiles, no-op preservation, sibling values, fresh complete
readback and stale-evidence rejection. Demo tests migrate sensors, edit/load both
tables with their original backups, and restore the original configuration. A
visual pass used Atiker/10k selection and confirmed both charts, the Over tail,
a20°C coefficient draft, engineering-unit review and successful simulated loading.
Physical verification remains on the consolidated checklist.

## Pressure-axis editing

Edit corrections also enables the pressure column for the ordinary15-point grid.
Each point can move strictly between its original neighbours; the endpoints have
one neighbour. The native absolute-edit branch4591c0..459278 calls506394, writing
record123/index without regenerating record124. This differs from the low-pressure
card handler, which rebuilds the curve. All other points and coefficients remain
unchanged unless explicitly edited in the same draft.

Input uses0.001 bar steps. The setter converts through binary floating-point bar,
multiplies by1000 and truncates. A stored-value preview appears when that changes
the requested millibar. Unchanged inputs preserve the exact existing value; the
complete stored axis must remain positive and strictly increasing. Prado View thus
also rejects zero and post-truncation collisions accepted by the native grid.
The usual review, complete backup, ordered vector loading and full readback apply.

`working_pressure_evidence.py --all-points` retains1,063 native grid cases in
`pressure_axes_evidence.json`: every index, both endpoints, exact/outside neighbour
bounds, millibar truncation and untouched coefficients. All serial calls remain
intercepted and the harness stops before UI refresh. The original default mode
still produces the working-index sweep. Go tests compare every case, preserve
unselected fields, and verify single-axis and combined coefficient plans. HTTP/demo
tests cover malformed requests, no write during staging, combined review/load,
original backup and restoration. Frontend checks cover stored-value collisions
and unchanged fractional values. Physical validation remains pending.

## Temperature-axis editing

The existing Edit corrections action also enables the eight numeric headings in
both temperature tables, including all21 known ordinary sensor combinations.
Over stays categorical and its axis cannot be edited; its coefficient remains
editable. Axis0=0 and axis9=255 stay unchanged. The native grid guards are45820e
and458a96; setters50603c/506130 write92/42 respectively. As with the getters,
RifMot uses the selected reducer curve and Rif uses the selected gas curve.

The native setter stages the integer temperature through float32, runs the
selected inverse conversion and clips the ADC result to a byte. The heading getter
then uses fractional forward conversion, adds0.5 and truncates. These steps can
change a requested heading. Prado View supplies the selected-curve conversion table
to the frontend so previews and chart drafts use the same stored temperature;
JavaScript does not reconstruct sensor curves. Whole-degree choices span the
selected curve's ADC endpoint temperatures. Requests that only saturate beyond
those endpoints are excluded. Existing unchanged headings preserve their exact
raw bytes, including noncanonical inverse/forward round trips.

Both requested and stored headings must fit strictly between original neighbours.
The complete draft must still increase after simultaneous edits. Stored collisions
that the native grid permits are rejected. Invalid numeric headings show an input
border and disable Review; no redundant review is offered when the stored heading
would be unchanged. Review/load still uses a fresh complete baseline, automatic
backup and full raw/file readback. Axis-only edits preserve coefficients, both
sentinels, other tables and unrelated settings. Axis and coefficient edits can be
reviewed together without changing sensor selection.

`temperature_axes_evidence.py` hash-checks the installed executable and executes
11,802 complete native setter/getter conversions,5,356 native neighbour-guard
cases and42 Over locks. Synthetic profiles exercise all21 selectors with signed
headings, endpoints and boundary rejection. It verifies the indexed byte record,
untouched raw siblings and all coefficient values; all serial calls are intercepted
and execution stops before UI refresh. The retained compact artifact is
`temperature_axes_evidence.json`. It does not establish firmware behaviour.

Go tests compare every native case and exercise complete axis plans/readback on
all21 profiles, no-op preservation and combined Over coefficient edits. HTTP/demo
tests cover default and migrated sensors, malformed fields, locked Over/sentinels,
staging without writes, combined review, automatic backups and return to baseline.
Frontend tests independently compare the same5,356 native grid cases and reject
fractional, missing, colliding and out-of-range inputs. Vehicle checks remain in
the consolidated checklist.

## Low rail-pressure thresholds

The conditional Low rail pressure tab uses the same chart/table workspace, with
Edit thresholds, bar values and twelve read-only petrol-injection headings. Each
threshold is independent; no increasing-pressure constraint is imposed. New
values must be finite and within0..12 bar. The native setter truncates bar×1000;
the draft chart and review use the actual stored millibar, with a preview when
it differs from the input. Explicitly unchanged values preserve their original
raw word, including noncanonical round trips and existing custom values.

Editing writes the whole189 vector while retaining every unedited sibling.
Review, fresh comparison, complete automatic backup and readback reuse the
existing restore flow. A changed timing heading between review and loading aborts
before writing. Fresh records3/120/121/55/189 must agree with the document;
missing evidence hides the live table. File views use stored values within the
supported profile. See [pressure settings](pressure-settings.md) for native
evidence and the distinction between product UI visibility and data availability.
