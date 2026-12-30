# AEB feature parity

The active goal covers calibration maps, injector/engine setup, pressure and
temperature configuration, starting/changeover/transient behaviour, diagnostic
configuration, and investigation of automatic calibration. OBD support is excluded
from the active goal at the user’s request. New feature development is paused at the user’s request; only the in-progress
gas-temperature increment and edit-control consistency pass are being finished. Vehicle checks are consolidated in
[vehicle-test-checklist.md](vehicle-test-checklist.md); Windows/Linux runtime
validation is excluded. The user has requested periodic commits of checked
progress; vehicle-dependent items remain explicitly pending.

## Current implementation

| Area | Implemented | Remaining |
| --- | --- | --- |
| Calibration map | Native axes/K values, live operating cell, file comparison, staged cell edits and coupled4×2 load/idle corrections with whole-table steps, complete backup/load/readback including extra stored row | Physical map/correction-write validation |
| Engine setup | Cylinder count3/4/5/6/8, RPM input/strength, dependent sequence reset; signed Bank2 correction with explicit12-point replacement | Vehicle validation; injection strategy and other adaptation controls |
| Injector setup | Native30-choice preset model, dependent map/parameter reset, indexed hardware/software IDs | Physical preset validation; additional capability profiles |
| Pressure | Low/working pressure, native15-point dependent curve, correction coefficients and all15 pressure-axis points; MAP presence control with six verified core/component profiles; MAP-absent twelve-point low rail-pressure chart/editor | Physical pressure validation and other sensor controls |
| Temperature limits | Low-temperature fallback/high diagnosis limits across all21 ordinary sensor combinations, native stored-value previews, representability-aware Off action | Firmware off-sentinel behaviour and physical validation |
| Correction tables | Pressure and both temperature coefficient editors, native selected-curve headings on all21 profiles, Over column and comparisons; pressure and temperature-axis editing | Physical validation |
| Temperature sensors | Seven reducer/three gas choices, complete drafts, ordered canonical restore, hidden component dependencies, full readback | Physical migration validation; unknown/custom sensors |
| Starting/changeover | Staged RPM/mode/delay, selected-curve temperature and warm start on all21 ordinary profiles; cylinder-transition injection count with native dependent reset; petrol/gas overlap in native20ms steps; capability-aware Start & Stop adaptation; saved-file/live review | Permanent start-on-gas, emergency/standalone modes and related controls |
| Transient response | Signed acceleration response, idle-entry leaning, Mazda leaning, cut-off return percentage/injection count and petrol after cut-off with native injection-count units; staged files/live review | Physical behaviour; extra-injection filtering and additional fallback rules |
| Extra-injection filtering | Coupled sensitivity/cut/time editor; native quantization, independent availability, inactive/sibling preservation, backup and verified restore on twelve contexts; visual/demo validation | Physical validation |
| Diagnostics | Existing live faults, clearing and injector checks; staged startup diagnosis and master legacy-mask reset; high gas-temperature limit; published per-fault editing handlers audited as inert | Other product profiles; no individual editing workflow in this build |
| Automatic calibration | Native control, reconnect/readiness, outer completion and capability evidence; basic Calibrate UI, live charts/RPM with Stop, durable before/after files, guarded owner and recording evidence; installed-product nozzle-fault routing audited; legacy advanced dispatch and operation24 helper recovered, typed runtime-mode guard; internal Reset/Restart/Force-finish wire primitives;233 exact reader, native region parameters and core file exclusion recovered | Fitted217/233 unavailable confirmed from retained capture; basic preflight accepts canonical unavailability with fresh194 proof. Physical command/reply validation pending; advanced lifecycle remains unimplemented for other supported profiles |
| OBD | Deferred at the user’s request | Outside the active goal |

All new write controls use staged review and the existing exclusive acquisition
owner. Complete configuration loading requires a fresh baseline, durable backup,
access/override checks, ordered writes, finalisation/reconnect and complete file
plus raw-payload verification. Failures stop without speculative retries or
rollback. The user's removal of a mandatory engine-stop software gate is retained;
the vehicle checklist can recommend stopped-engine procedures.

## Temperature sensor editor

Configuration → Setup → Temperature → Edit uses AEB's actual object IDs and labels.
Reducer then gas changes follow the separately recovered native handlers. The
complete draft re-encodes established raw thresholds/axes, optional file-backed
changeover references and pre-injection temperature. Selecting current sensors
preserves the file byte-for-byte. Unknown profiles or malformed dependencies fail.

The comparison shows sensor names and actual temperature changes in its main
table. Temperatures whose engineering value is preserved are expandable together;
raw changes remain part of the plan and audit. Unavailable ECU settings remain
separate. A raw dependency is reviewed and written even when a pre-injection
engineering value has identical file text before and after the sensor change.

Restores use the canonical twelve-byte signed bank-correction vector, not AEB's
ambiguous legacy nine-point indexed axis routine. All twelve bank trims are
reasserted and verified even when their file values are unchanged. Fresh selector,
full bank-vector and component availability evidence are mandatory. Extended
record261 is unaddressable on legacy0 and cannot be accepted as an available
write target. An available pre-injection241/11 is encoded with the selected reducer
curve; unavailable components are not promoted from file defaults into live writes.

Complete reads support all21 established ordinary sensor combinations on the
existing ECU0x38/legacy0 capability profile. Specialized editors still retain their
own profile gates; this does not establish custom sensors, CNG or other hardware.
Temperature-limit controls now support those selected curves. Injector presets
and other specialized transformations retain their independent profile gates.

## Evidence and validation

- Native map, engine, injector preset, pressure, temperature-limit and correction
  evidence is described in the corresponding focused documents below.
- Sensor arithmetic matches12,978 inverse calls,4,608 byte-valued fractional
  forward calls, extra full-word samples and441 complete component conversions.
- Complete raw/file migration matches210 native parent cases. Native canonical
  file loading preserves varied signed bank trims on all21 ordinary selectors.
- Go planner/readback tests cover all210 transitions, forced canonical bank
  verification, raw pre-injection dependencies, missing/malformed availability and
  actual temperature quantisation. Owner tests cover backup races, restart bank
  corruption and component readback failure.
- HTTP/demo tests cover editing both sensors, no write during staging, review,
  load, original backup and return to baseline. Visual review confirmed the small
  editor and grouped comparison, then a successful simulated load.
- Low/high temperature options additionally match all1,428 native setter/getter
  cases across21 profiles. Selected-curve vector plans, complete readback and
  change-sensor/edit-threshold/restore-baseline demo flows are verified.
- Both temperature correction headers additionally match10,752 native getter
  cases. Coefficient plans and complete readback cover both tables on all21
  profiles; migration/edit/backup/return demo flows and visual charts are verified.
- Working-pressure edits match941 native grid cases, preserve coefficients and
  reject stored values that collapse neighbouring axis points. Combined low/working
  drafts, stale-evidence checks and demo backup/readback are tested.
- Warm-start options match153 native threshold cases, eight flag transitions and
  four capability cases. All21 ordinary profiles and combined demo backup/load/return
  flows are tested; native toggle resets are included in review.
- Changeover temperature options additionally match483 complete native dispatch
  cases across all three gas curves. Staged plans cover all21 profiles; saved-file
  controls, sensor races, backups and complete readback are tested.
- Temperature-axis edits match11,802 native conversions and5,356 grid cases on
  all21 ordinary profiles. Complete plans/readback, untouched sentinels and
  coefficients, HTTP/demo backup/load/return and frontend collision checks pass.
- Go tests, frontend type/accessibility checks and frontend tests pass. The embedded
  bundle and macOS app are rebuilt as part of each UI increment. Vehicle validation
  remains a separate requirement, not implied by these offline results.

## Next implementation work

The [configuration backlog](configuration-backlog.md) now records the primary
native form inventory, exact unresolved control names and investigation order.
Its361 declarations are not feature counts or percentage completion. The earlier
1–2 increment estimate was too optimistic for broad configuration parity.

1. Validate the new bank-correction editor during the consolidated vehicle
   checks. Native signed levels, uniform replacement, original nonuniform backup
   and complete readback are covered offline; the points are not cylinders.
2. Extra-injection filtering, ordinary petrol operation and starting controls are
   implemented offline. Resolve remaining product-specific branches and priming.
3. Investigate remaining sensor calibration, level and engine/injector strategy
   controls. Heating enable and measured legacy values are implemented; parameter
   editing still needs product routing. Advanced heating and valve preactivation
   are not advertised by the retained fitted capture; classify other contexts.
4. Classify remaining map/calibration and other declared product functions.
   Fitted217/233 unavailability is already established; basic command/reply
   validation remains pending. OBD stays outside scope.
5. Complete the consolidated vehicle checklist when the car is available,
   including full restore, pressure/temperature migration, diagnostic resets and
   the new staged editors. Offline tests do not establish physical behaviour.

Use bounded searches and the focused evidence rather than repeatedly tracing
already-established routines. Re-run native matrices when their model/harness
changes, not for unrelated UI edits. Reuse installed frontend dependencies for
incremental builds; the clean build script additionally installs dependencies.

## Focused references

- [Injector/engine setup](injector-setup.md)
- [Valvetronik and MultiAir](engine-options.md)
- [Bank 2 correction](bank-correction.md)
- [Pressure settings](pressure-settings.md)
- [Temperature limits](temperature-settings.md)
- [Sensor selection and migration](sensor-selection.md)
- [Gas-level sensor investigation](level-sensor.md)
- [Correction tables](correction-tables.md)
- [Complete configuration restore](configuration-restore.md)
- [Staged changeover setup](changeover-setup.md)
- [Diagnostic configuration](diagnostic-settings.md)
- [Transient response](transient-response.md)
- [Extra-injection filtering](extra-injection-filtering.md)
- [Petrol operation](petrol-operation.md)
- [Starting controls](starting-controls.md)
- [Injector heating](injector-heating.md)
- [Automatic calibration investigation](automatic-calibration.md)
- [Configuration workspace](configuration.md)
- [Vehicle test checklist](vehicle-test-checklist.md)
