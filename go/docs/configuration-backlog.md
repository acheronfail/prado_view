# Configuration parity backlog

This audit replaces the open-ended “other extensions” entries with native control
names and an investigation order. The base revision for this update is `fae1b0b`; the report retains the referenced
source hashes, including bank editing and extra-injection compatibility. It does not
claim completion of the active goal: vehicle validation remains required, and
several configuration families still lack a dedicated Prado View editor.

## What was inventoried

`research/configuration_inventory.py` reads the hash-checked installed EXE without
executing it. It extracts the primary `TFormConfig`, walks every declared input,
grid, action and additional direct interaction handler, and resolves bound event
names against published method-table candidates. It retains full paths, bounds,
steps, units, embedded value bindings, explicitly hidden ancestors and every
candidate handler address. It never chooses the first matching event name.

The retained report has **361 declarations across19 tabs**:300 inputs/grids and61
actions, including form/image interactions. There are132 declarations mapped to
implemented editors,20 mapped to partial support,1 read-only,12 explicitly OBD
and196 unreviewed. These are **not feature counts or completion percentages**.
A feature can use several controls, several controls can edit the same record,
and many declarations are navigation or product-specific views.

Coverage is a separate, explicit manual review in
`research/configuration_coverage.json`, backed by referenced implementation/docs
and their current hashes. Merely finding a source file is not proof of semantic
parity. “Implemented” here means the mapped offline workflow exists; it does not
mean vehicle validation has passed. “Partial” includes a stored value that is
restorable but lacks an editor, or only part of a native control's choices.
“Unreviewed” means evidence is still required, not that support exists or that
work has been excluded. Only OBD is explicitly excluded by user instruction.

Design-time visibility, an event address, an available vector and a default file
value do not individually establish firmware support or safe write semantics.
Embedded frame internals and the other AEB forms are not recursively expanded;
those remain separate sources. Basic calibration and diagnostics already have
focused investigations outside this primary configuration form.

## Declaration ledger

| Native tab | Implemented | Partial | Read-only | OBD excluded | Unreviewed |
| --- | ---: | ---: | ---: | ---: | ---: |
| TabCambio | 33 | 0 | 1 | 1 | 19 |
| TabLambda | 1 | 0 | 0 | 0 | 11 |
| TabEmissioni | 4 | 0 | 0 | 0 | 18 |
| TabSensore | 34 | 1 | 0 | 0 | 24 |
| TabVariatore | 0 | 0 | 0 | 0 | 2 |
| TabPressione | 0 | 4 | 0 | 0 | 1 |
| TabTemp | 0 | 7 | 0 | 0 | 2 |
| TabKCoefficienti | 9 | 1 | 0 | 0 | 6 |
| TabFlexFuel | 0 | 0 | 0 | 0 | 2 |
| TabCorrezioni | 3 | 0 | 0 | 0 | 5 |
| TabBenzina | 15 | 0 | 0 | 0 | 16 |
| TabFiltroBenzina | 3 | 0 | 0 | 0 | 0 |
| TabIniezione | 0 | 0 | 0 | 0 | 19 |
| TabTaratura | 9 | 2 | 0 | 0 | 0 |
| TabAutoTar | 20 | 0 | 0 | 11 | 0 |
| TabTest | 0 | 0 | 0 | 0 | 13 |
| TabAutocalibrazione | 0 | 6 | 0 | 0 | 28 |
| TabAutoCalNew | 0 | 0 | 0 | 0 | 10 |
| TabContrBenz | 0 | 0 | 0 | 0 | 0 |

Twenty additional declarations outside individual tabs are unreviewed; they are
included in the totals. No missing tab or unmatched coverage entry is silently
accepted by the generator. The ledger is a research index, not a proposed UI:
Prado View should continue grouping technician tasks into small existing editors.

## Investigation order

| Family | Exact native entry points to investigate | Required evidence before an editor |
| --- | --- | --- |
| Bank correction | `EditCorrBancata2`, `EditCorrBancata2MP32`; handler470a90 | Implemented offline: signed native levels, explicit uniform replacement, grouped review, original backup and verified restore. Physical validation pending |
| Extra-injection filtering | `CheckExtraInj`, `TrackBarExtraInj`, `CheckTagliaExtraIniettate`, `EditRiconoscimentoExtrainiettate`, `EditTempoExtrainiettate` | Coupled editor implemented offline, including native time steps, inactive/sibling preservation, named review, backup/readback and visual/demo checks. Physical validation remains |
| Petrol fallback and contribution | `RadioGas`, `RadioRientro`, `RadioBenzina`, high-RPM radio controls, `CheckGoToPetrolWhenTGasMin`, `CheckIniezioneContinua`, `CheckSplitFuel` | Idle/high-RPM encodings, native resets, codecs and classification recovered in `petrol-operation.md`. Complete-file compatibility is verified across48 profiles; reads/backups and existing diagnosis edits preserve the new states. The ordinary coupled editor is implemented with fresh native capability gates, named review, original backup and verified restore. Partial petrol now has its audited compound editor; extended delay and other product routing remain. Physical validation pending |
| Starting and changeover | Third `ComboCambio` choice, `EditPartenzeEmergenza`, `EditCicchetto`, monofuel controls, injector heating and valve preactivation | Ordinary three-mode changeover and emergency allowance implemented offline with native routing, capability-aware editing, review/backup/verified restore. Monofuel mode, priming and all ten starting/filter parameters are now implemented offline with positive matching reads, named review and verified restore. Legacy/advanced heating and valve preactivation are implemented offline with native evidence and capability gates; alternate product contexts remain. Advanced heating and valve preactivation are not advertised by the retained fitted capture; other product contexts remain research work. See `starting-controls.md` |
| Pressure, temperature and level sensors | `ComboSensorePressione`, `ComboSensoreMap`, offset/slope controls, `ComboSensore`, level thresholds, `DrawGridPressColl`, custom temperature controls | Calibration dependencies, units, product/profile migration and measured availability; current pressure/temperature correction editors remain independent |
| Engine/injector extensions | `ComboFullGroup`, `CheckValvetronik`, `CheckMultiAir`, `CheckRPMFromCamshaft`, `CheckTurbo`, electrical/timing controls | Strategy/preset dependencies and actual capability; individual electrical writes must not be inferred from the existence of preset restoration |
| Calibration workspace extensions | Map variants/selection actions, calibration RPM/temperature settings, remaining legacy/new calibration declarations | Fitted workflow selection and persistence. Existing physical217/233 unavailability must not be replaced by file defaults; basic command/reply validation still needs the car |
| Other declared product functions | Lambda/emulation, flex-fuel, timing-advance, test/development and embedded frame controls | Establish applicability to the fitted ECU first, then classify explicitly. A hidden control is not automatically unsupported or outside scope |

OBD panels and the explicitly named OBD changeover-delay control remain excluded.
Other groups must be classified using native routing and ECU evidence; this list
is not permission to invent record IDs or expose every raw native control.

## Concrete finding: bank correction updates twelve indices

Both bank-correction inputs bind `EditCorrBancata2KeyPress`, uniquely located at
`470a90` for this event in the installed binary. Its full body is retained with
its hash in the report. The Enter path starts index0, passes the input to indexed
setter50a990, repeats through index11, then reads index0 for display. The native
simple input submits the same requested value to twelve indices. The indexed
conversion is now verified by the native execution below. No percentage unit or
per-cylinder interpretation is established.
Both DFM widgets declare−20..20 with whole-number steps.

The follow-up [bank-correction investigation](bank-correction.md) now executes
that handler and the complete indexed conversion: every requested native level
becomes the same signed byte at all twelve indices. The simple editor is
implemented with explicit nonuniform replacement review and the original curve
preserved in its backup. No percentage unit or cylinder mapping is inferred.
Physical validation remains pending. Extra-injection flags, timing conversion and complete-file compatibility are now
recovered in the [focused investigation](extra-injection-filtering.md). The coupled editor is now implemented offline. Petrol fallback/contribution is
the next unresolved family in this investigation order. Its [focused investigation](petrol-operation.md)
now verifies1152 native mode write branches,800 classification cases and12004
timing conversions. Complete core/component audits now establish48 compatible
profiles. The ordinary file-backed editor now handles eleven declared controls, with native
capability gates, dependent resets and verified restore. Extended delay and
partial/product routing remain; physical mode validation is pending.

The emergency allowance investigation resolves its two published handler
candidates (`47b45c` and `557670`): the primary form uses47b45c and widget10a8 to
write byte213. The complete handler is verified across all256 inputs and48 flag
contexts. The generic557670 candidate remains a separate path. Other event names
also repeat across classes; the inventory continues retaining every candidate
rather than choosing the first string match.

## Reproduce and validate

From the repository root, using the same original EXE as the other investigations:

```sh
python3 go/research/configuration_inventory.py /path/to/__out_release_S.exe \
  --output /tmp/configuration-inventory.json
```

Only the existing DFM parser and Python standard library are used. No Wine,
Unicorn, serial device, network, application startup or Go test matrix is needed.
The executable hash, named coverage entries, reference paths and focused native
fingerprints must match. A changed reference hash calls for review; it does not
automatically prove that coverage remains correct.

The remaining work is broader than the earlier1–2 increment estimate. The core
read/review/backup/load/chart workflows exist, but these feature families still
need capability classification and implementation where supported, followed by
the consolidated vehicle checks. A reliable smaller estimate requires resolving
those product gates; declaration counts cannot provide one.

The [heating investigation](injector-heating.md) now adds the three legacy
parameters to the shared ordinary checkbox editor. Runtime bounds are verified
across application access levels, separate from ECU capabilities. Named typed
review, original backup, fresh capability checks and complete verified restore
are implemented offline. Advanced241 and valve preactivation now have capability-gated editors; other
supported contexts and physical validation remain.

The [engine-options investigation](engine-options.md) implements Valvetronik and
MultiAir with native flags and a measured capability gate. Camshaft RPM remains a coupled path requiring other-hardware workflow evidence;
injection strategy/turbo now have the audited editor described below.

The [level-sensor investigation](level-sensor.md) establishes19 selector codes,
preset resets (including same-selection resets),2048 native threshold conversions
and12 Confirm guards. The installed DLL/dropdown and capability gates are now verified and the staged
preset/custom editor and MIN/MAX/FIND workflow are implemented offline. Full-tank recognition is capability-gated and implemented offline; alternate products and vehicle validation remain.
Camshaft249 binding and fitted unavailability are now retained explicitly in
`engine-options.md`; the other-hardware coupled workflow remains research work.

The [MIN/MAX/FIND workflow](level-range.md) has192 native capture cases,528
complete FIND cases, verified owner capture/load/clear and a visually reviewed
guided panel. Endpoints live in native18, outside .ml8; original references are
saved in a linked JSON sidecar before mutation. Physical validation and alternate-product applicability remain.

[Full-tank recognition](full-tank-recognition.md) is implemented with native
Flag5/vector250 mapping,194 byte15 gating, a compact existing-editor checkbox,
named review and complete backup/readback. The retained fitted ECU does not
advertise it and250 is unavailable; its UI remains absent on that profile.

[Injection strategy/turbo](injection-strategy.md) now has a staged editor for the
three installed choices and turbo adaptation on the audited version0/default-
temperature profiles. All30 injector reset models and the full-group axis reset
are embedded with provenance; native cylinder checks, named grouped review,
automatic original backup, simulated owner loading and restoring the original
custom-map backup are verified offline. Both mapped controls are implemented for
this scope. Grouped-MJ labels/applicability, other product/profile contexts and
physical validation remain; this does not classify the unreviewed declarations
or widen every legacy typed editor.

[Pressure-sensor setup](pressure-sensor-setup.md) now implements the installed
three-preset dropdown with MAP-calibration reset, native mode bits and reducer
migration. Seven handler presets/core/component profiles are researched, but the
installed personalisation gate offers only AEB013/AEB025/AEB5P5. The declaration
remains partial because alternate personalisation workflows remain. Custom
calibration and numeric bounds are now established and implemented. Offline backup/load/return and failure tests
pass; physical validation is pending.

Custom differential/external MAP calibration now shares the pressure sensor
editor, with native numeric conversion, stored-value previews, Standard reset,
review and original backup/verified restore. Its four numeric inputs and MAP
combo are mapped to implemented offline workflows. Positive calibration evidence
and existing profile gates remain; alternate products and physical accuracy are
not inferred from a successful stored-word transaction.

Valve preactivation now has a [native-backed editor](valve-preactivation.md),
with complete handler, core-layout and component-conversion audits. Its captured
fitted capability remains clear. Advanced heating241 is implemented offline as described below.

[Advanced heating](advanced-injector-heating.md) now has measured field/unit
mappings,378 dynamic-bound contexts and5811 conversion cases. The runtime peak
limit depends on record74 and timer clock121. The editor, measured native
component commit, typed review and backup/verified restore are now implemented
offline. Its six declarations are included in the coverage ledger; physical
validation remains.

[Monofuel, priming and starting filters](monofuel-starting.md) now have all ten
parameter mappings, native codecs, complete core/component compatibility and
panel/product/role routing evidence. Mode-aware editing, all ten parameter inputs,
fresh matching-read gates, named review and original backup/verified restore are
implemented offline. The radio controls are local navigation, represented by two
compact disclosures; they are not persisted modes. Twelve declarations join the
implemented ledger. Physical starting validation remains. Used-start counter78
now has its separate [maintenance workflow](emergency-start-counter.md), distinct
from the saved213 allowance, with its own native metadata dependency and durable
before/after audit. Its action adds one implemented declaration; physical
validation remains.

[Petrol extension routing](petrol-extensions.md) now resolves the inverted
partial-petrol flag, requested Gas-radio selection and actual native VCL callback
behaviour. Two additional timings have mode/access gates; minimum-gas-time fallback
has separate saved, capability and hidden-view state. The384-profile complete-file/core/component audit and compound partial-petrol
editor are now implemented, including preserved custom values, named review and
original backup/verified restore. One declaration joins the implemented ledger.
Other timing/visibility paths and physical validation remain.

The [petrol injection filter investigation](injection-filter.md) now has native
codecs and retained fitted read evidence for113/114/115/152, plus the shared61
axis. All three declarations have a staged editor under Corrections, with
strict matching live-read evidence, quantisation/neighbor checks, named review,
original backup, full verified readback and backup return tested offline.
Shared RPM headings remain read-only here. Wider product-role routing and
vehicle validation remain.

[Minimum gas-time fallback](minimum-gas-fallback.md) now has its native-backed
ordinary-profile staged checkbox, positive fitted capability evidence, sequence
guard,768 complete core/component contexts, named review, original backup and
verified restore. One declaration joins the implemented ledger. AEB explicitly
hides its checkbox independently of capability; Prado View provides its own
capability-gated task UI. The unlabeled160/0 and160/2 timings, full advance-
sequence workflow and other product routing remain research work.

[Calibration settings](calibration-settings.md) now adds nine staged controls
under Calibrate: ordinary settings first, advanced parameters in a disclosure.
Native numeric bindings/handlers, all three temperature curves, eight-point
default replacement, stored-value preview, fresh reads and original backup/
verified restore are implemented offline. Fitted122 is unavailable and omitted.
Two nozzle-limit declarations are classified partial: their219 slots/codecs are
known, but the installed product gate is false and alternate workflow routing
remains. This does not claim automatic calibration itself is vehicle-validated.

[Manual calibration corrections](manual-corrections.md) now have the coupled
4×2 load/idle editor, separate native whole-table steps, actual K/level review
including stored row13, original backup and full verified restore. Native-state
parity, sequential saturation, owner failure/race checks, HTTP/demo integration
and visual checks pass offline. Nine declarations move from partial to implemented;
physical validation remains. The separate acceleration plus/minus declarations
continue to map to the existing116 stepper.

[Selected-region map steps](map-selection.md) now implement native rectangular
selection adjustments and whole-visible-map selection, distinct from load-based
corrections. All144 native arrow-event cases, unsigned underflow, step bounds,
repeated draft effects and unchanged extra row/149 levels are tested offline.
The step input moves from partial to implemented; its two arrows move from
unreviewed to implemented. Axes/map variants/reset actions remain independent.

[Map axes](map-axes.md) now have staged manual RPM/time-point editing, native
rounded time encoding, exact raw no-op preservation, named review, complete fresh
axis/timer evidence, original backup and verified restore. Native3001-codec and21
complete-dialog cases, owner failures/races and HTTP/demo checks cover the ordinary
12×12 profile. The reference-editor declaration is now implemented, including the native
interpolation actions described below. Physical validation remains pending.

[Axis spacing](map-axes.md#even-spacing) now reproduces both complete native
generators, integer/floating widget assignment, exact last points and native
sub-minimum generated RPM values. All7801 RPM maxima,26 time maxima and72 combined
commits match. Draft generation followed by explicit refinements, grouped ordered
review, original no-ops and backup/verified return are tested offline. The one
reference-editor declaration moves from partial to implemented; map variants and
adaptation remain separate work.

[Factory map reset](map-reset.md) now has explicit current-injector reset staging,
exact-target review, fresh reset-source admission, original backup, verified
readback and its own recorded event.180 native confirmation/data routes and60
progress-enabled core baselines bind it to the existing337-parameter preset
model. The additional stored K row and full-group time-axis handling are included;
flags/injector identity remain unchanged. One declaration moves from unreviewed
to implemented for the established30-preset/module0 profile. The separate
software-code32 resource9 branch and physical validation remain.

[Map K](map-factor.md) now names and edits188 using AEB's four nominal choices.
Native byte/readback mappings, all starting-byte setters, complete Enter/read-only
paths and fitted read support are established. Custom bytes remain explicit and
unchanged until replaced. Named review, fresh admission, original backup, scalar
ACK rejection, full readback and original return pass offline. One declaration
moves from unreviewed to implemented; physical behaviour and other profiles remain.

[Correction-map display](correction-map.md) now provides the separate signed12×6
record235 snapshot, native paired RPM headings and file/ECU comparison with
Before/After/Changes. Native getter/heading evidence, retained fitted positive
reads, complete matching live evidence and visual/demo checks cover the ordinary
profile. Two navigation declarations are implemented. The grid now also has native-backed
standard-role set/add/percentage rectangular edits, exact custom no-ops, grouped
review, automatic original backup and verified return. Native19,968 arithmetic
cases,144 complete events and513 setter inputs cover operations and limits;
fresh evidence, backup failure/race/NACK/corruption and HTTP/demo tests pass.
The grid remains partial because wider application-access editing is pending. The
separate208 contribution grid was unavailable on the fitted capture and retains
its pending classification. Physical display agreement remains on the checklist.

[Sensor operating modes](sensor-operating-modes.md) now resolves the pressure
selector truth table, internal/external source bit, three temperature-source
flags and engine parameter arithmetic. Native24-profile core/component audits,
32 complete source migrations,64 pressure events,32 reducer events and5,442
numeric bodies establish the next implementation dependencies. Eleven controls
are classified partial for this recovered research; their dedicated workflows
and applicability gates remain pending. Gas/engine temperature modes require
compound re-encoding, not flag-only writes. The fitted capture has positive basic
gas-mode/138/139 reads but canonical unavailable102 on the engine path; the
legacy158 axis/bank alias is retained explicitly. No production guard is widened.

The gas-temperature changeover increment is implemented for the audited ordinary
profiles. Its conversion planner matches42 native transitions over21 sensor pairs,
with a768-context core audit. The existing changeover editor now stages both the
requirement and selected-curve threshold. Full matching dependencies are required
for review/load; backup, readback and original-file return have simulated coverage.
Vehicle validation remains pending. New feature development is paused at the
user’s request while edit-control consistency is completed.
