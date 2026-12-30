# Consolidated vehicle validation

Implementation can continue offline before running these tests together. The car
was deferred by the user on 2026-11-09. No test below authorises unsolicited ECU
access. Record each actual result and its evidence rather than treating this
checklist as a completed test. Windows/Linux runtime checks and OBD support are outside this goal.

## Shared preparation

- Close AEB. Connect one Prado View owner to the intended ECU and retain identity,
  serial, profile, date and initial fault/override state.
- Power the ECU with the engine stopped for initial configuration checks. Retain
  the removal of the application's engine-stop restriction; this is test setup.
- Read and save a NEW complete baseline from this connection. Retain raw action
  evidence and backups outside the source tree. Do not reuse an earlier capture
  as the test baseline. Inspect each proposed difference before loading.
- Restore and verify that baseline between write cases. Stop a case on an
  unexpected result; a lost link does not prove restoration or successful loading.

| Case | Implementation | Validation still needed |
| --- | --- | --- |
| Complete configuration restore | Offline tested, macOS built | Use the verified editor for a one-second delay change, then load the fresh baseline. Confirm preamble, programming date, reconnect, complete matching readback and backup. |
| Petrol operation | Ordinary idle/high-RPM editor, native defaults,40 capability gates, full timing/widget domains, review/backup/restore, serial-owner races/corrupt readback and demo visual flow verified offline | Compare current modes, RPM limits, threshold and contribution time with AEB. Stage each mode and cancel first; confirm inactive controls hide and mode changes show dependent resets. With a fresh baseline and the engine stopped, review a reversible mode/threshold change, load it and verify3,100,160,161 plus complete readback. Confirm160 words0/2, other flags and original backup remain exact. Restore baseline before running-engine assessment. Then observe actual idle/high-RPM behaviour only under an agreed vehicle procedure. Return-delay445 and partial/product-specific modes remain unimplemented; readback alone does not validate physical fuel behaviour. |
| Ordinary gas-start mode and emergency allowance | Native mode/helper and all allowance values verified offline; complete-file/component modes match, GUI/API/serial-owner backup and readback tests pass, visual demo flow checked | Compare AEB's current changeover mode and emergency allowance with a fresh Prado View read. With the engine stopped, stage Start on gas plus a small reversible allowance edit; inspect the two named differences and cancel first. Then load, verify16 and213 plus complete readback, and confirm15/17/110, warm-start flags and all unrelated settings are unchanged. Confirm the original backup and restore it before normal engine starting. Reopen a gas-start configuration and confirm normal-mode editing offers1600rpm when no previous RPM is stored; verify preserved delay/temperature. Do not interpret255 as unlimited or test an actual emergency-start procedure without separate evidence and agreement. Physical start/changeover behaviour remains pending. |
| Calibration map read/cursor | Offline tested and demo visually checked | Compare all visible axes and values with AEB. Observe the operating cell with appropriate running-engine data; distinguish petrol time from gas time. |
| Calibration map draft/save | Offline tested | Stage one cell, cancel and confirm no write. Save a staged file copy and reopen it; confirm only the selected value changed and the extra stored row remains intact. |
| Calibration map load | Offline row-write and demo restore tested | With engine stopped, review a single one-step K change, apply it, verify its row and the complete configuration, then restore baseline BEFORE running the engine. Confirm every unselected cell and extra stored row match baseline. |
| Engine setup | Native constants, offline dependency tests and demo review/load/backup tested | Compare the current count, RPM mode and signal strength with AEB. With engine stopped, stage an RPM-strength change and confirm sequence preservation; apply/read back, then restore baseline. Stage a count change and inspect the grouped sequence reset, save/reopen the draft and cancel without applying initially. Any supervised count-write test must restore the fresh baseline before starting the engine. Do not infer physical harness order. |
| Injector setup | All30 native preset candidates, indexed IDs, offline restore/readback and demo UI tested | Compare AEB's current name, timing/current settings and map. With engine stopped and a fresh backup, stage/cancel a different preset, inspect the grouped map reset and verify no write. For a supervised load case, review all available changes, load, confirm both type bytes and all available reset values, then restore/verify the original baseline before starting the engine. Retain the legacy pressure-profile exclusion; do not perform a running-engine test with an injector preset that differs from the fitted hardware. |
| Pressure sensor preset |128 native outer routes, installed dropdown/product gate, seven core/component profiles, staged dependency tests, owner failure/return tests and HTTP/demo workflow verified offline | Compare the stored preset name with AEB. Keep a fresh original full backup, then stage/cancel an installed preset and inspect its differential/MAP calibration, MAP mode and any reducer-curve migration. In a supervised stopped-engine test, load a reversible preset, verify full120, flags3, selector134 and all available temperature dependencies (including241/11), and confirm bank corrections158, gas selector, internal MAP calibration and unrelated settings remain exact. Restore the ORIGINAL complete backup and verify its coefficients, mode and temperature values before running. Do not run with a preset that differs from fitted hardware. Successful readback does not establish pressure accuracy. Custom calibration is covered by the separate check below; other-product preset choices are not exposed. |
| Custom pressure / MAP calibration |13,004 native numeric conversions,48 indexed handlers; exact preview/no-op/bounds and owner/HTTP backup/load/return/failure tests verified offline | Compare stored coefficients and units with AEB. With a fresh stopped-engine baseline, select Custom and cancel without changes, then stage one small reversible coefficient change. Confirm negative-input stored previews and that untouched negative values remain exact. Review/apply/read back the full120 vector, including unchanged internal MAP, flags, temperature curves and all other coefficients; restore the original full backup. Separately review a Standard MAP reset (100/500), load/verify/return and confirm pressure coefficients stay unchanged. AEB013 keeps the MAP selector disabled. Do not infer physical pressure accuracy from a successful protocol test; retain the original calibration before running. |
| Low gas pressure / correction curve | 18 native arithmetic cases, offline planning and demo review/load/backup tested | Compare the current low/working pressure and all15 correction points with AEB. Stage/cancel a 0.005-bar threshold change and confirm no write. With a fresh backup and engine stopped, review the dependent curve, load/read back both vectors123/124, then restore and verify the original baseline before running. Do not leave a regenerated curve applied as a tuning experiment. |
| Working pressure | 941 native grid cases, working-only plans, combined drafts and demo backup/readback tested offline | Compare working pressure and adjacent axis points with AEB. Stage/cancel a small change within the current neighbour bounds. With a fresh stopped-engine backup, apply/read back vector123 and confirm every correction in124 and all other axis entries remain unchanged. Restore and verify baseline. Separately review a combined low/working draft to confirm the curve reset is explicit; do not leave tuning changes applied. |
| Gas temperature limits | 68 native setter/getter cases, capability gates and offline/demo restore tested | Compare the fallback state, threshold and high diagnosis limit with AEB. Confirm capability194 and diagnosis28 determine availability. With a fresh backup and stopped engine, stage/cancel fallback enable (0°C) and disable (-40°C sentinel), then review/apply/read back a supported threshold change; confirm vector81 siblings remain intact and quantised Celsius agrees with AEB. Restore/verify baseline before running. High threshold editing must not enable diagnosis or clear faults. |
| Selected-curve temperature limits | All1,428 native cases,21 staged plans and demo migration/edit/return flows verified offline | On the actual fitted sensor selection, compare the low/high readings and stored-value preview with AEB. Confirm existing capability/diagnosis gates. Stage/cancel and, when supervised, load a representable threshold, verify the full vector81 and unchanged siblings, then restore baseline. For Landi, confirm the host shows the unrepresentable-Off explanation; establish firmware sentinel behaviour separately rather than assuming a displayed value disables fallback. Do not change the fitted sensor just to exercise this case. |
| Pressure-axis points | 1,063 native grid cases, single-vector/combined plans and HTTP/demo backup/load/return tested offline | Compare all15 headings with AEB. Stage/cancel one interior point and an endpoint, confirming coefficients are preserved. With a fresh stopped-engine backup, load a small reversible axis edit between its neighbours, verify complete123 and unchanged124, then restore and verify baseline. Include a stored-value preview case without leaving a tuning change applied. |
| Correction coefficients | Native scales, 512 axis cases, single-vector plans and all-three-table demo restore/backup tested | Compare pressure and both temperature tables with AEB, including the eight numeric temperature headings and Over column. Stage/cancel one correction. With a fresh backup and stopped engine, apply one small reversible coefficient change per available table; verify the full coefficient vector, all unchanged axes/sentinels and unrelated tables. Restore and verify baseline between cases before running. Compare stored percent and heading rounding with AEB. |
| Temperature-axis points | 11,802 native conversions,5,356 guards,42 Over locks, all21 profile plans/readback and default/migrated demo flows tested offline | On the fitted sensors, compare both tables with AEB. Stage/cancel a cold, interior and hot numeric heading; confirm Over has no axis input and its coefficient is independent. With a fresh stopped-engine backup, load a small reversible axis edit, check the stored-heading preview against AEB, verify the complete42/92 vector plus untouched sentinels and coefficients, then restore and verify baseline. Do not change the fitted sensor choice merely for this test. |
| Selected-curve correction charts | All10,752 native headings, both table plans on21 profiles and demo migration/edit/return verified offline | On the fitted sensor configuration, compare both tables with AEB, including negative-heading rounding and Over. Stage/cancel one coefficient and confirm the axes remain fixed. During a supervised load, verify the whole coefficient vector and all unchanged axes, then restore baseline. Do not change sensor selection merely to exercise this case. |
| Configured sensor names | Native object IDs and inverse arithmetic verified offline; display implemented | Compare both configured names with AEB, including its object-ID ordering. This does not identify physically fitted hardware. Sensor writes are still pending full dependency implementation; do not treat this read-only case as a sensor-change test. |
| Complete configuration reads with ordinary sensors | All21 known profiles tested offline | Compare a fresh Prado View backup with AEB on the fitted sensor configuration, including pre-injection temperature when241/11 is available and all12 bank corrections. Do not change sensor selection merely to exercise this read case. |
| Sensor changes | Native core/component evidence, all210 planner cases, owner failure tests and demo visual load verified offline | With a fresh stopped-engine baseline, stage/cancel a known sensor change and inspect the main temperature changes plus preserved-temperature disclosure. For a supervised write case, keep the engine stopped, review/load, verify selector134, all12 signed bank corrections and every available temperature dependency including241/11. Restore and verify the original fitted-sensor baseline before starting. Unknown/custom sensors and an available extended261 remain excluded. The legacy AEB GUI record158 axis can be investigated separately; it is not used by PradoView. |
| Pre-injection temperature in complete-file restore | Native conversion, captured frame layout and simulated lifecycle verified; captured ECU reports unavailable | First establish241/11 availability. If unavailable, confirm comparison marks it unavailable and writes nothing for it. Only on an available supported ECU, review a representable0..40°C change in a complete file, retain the fresh backup, load and verify the exact word plus engineering value, then restore baseline. This does not require changing the fitted sensor. |
| Petrol after cut-off | 512 native unsigned setter/getter cases, translated injection units, native1/0 defaults, complete plans and demo backup/load/return tested offline | Compare the current On/Off state and injection count with AEB. Stage/cancel On and a count change; confirm no write. With a fresh stopped-engine backup, review/load a small reversible change, verify scalar106 and unchanged neighbouring transient settings, then restore/verify the fitted baseline. Physical cut-off response requires a separate supervised operating test; an idle check does not validate that behaviour. |
| Low rail pressure (MAP absent) | 13,137 native conversions, twelve native headings, owner race/corruption checks and demo review/backup/load verified offline | On an actually supported MAP-absent installation, compare all twelve thresholds and timing headings with AEB. Confirm missing189 hides the table. Stage/cancel a threshold. With a fresh stopped-engine backup, load a small reversible change, verify full189, unchanged55 and all siblings, then restore/verify baseline before running. Compare the stored-value preview. Do not change the fitted MAP setting merely to expose this test. |
| MAP sensor fitted | 96 native handler cases, six core/component profiles,126 selected-sensor combinations, owner race/corruption tests and demo backup/load/return verified offline | Compare the fitted state with AEB and the installed sensor. Stage/cancel a change; confirm no write. With a fresh stopped-engine backup, review/load a reversible mode change, verify complete record3 and unchanged120, confirm the other configuration sections remain readable, then restore/verify baseline before running. Do not leave a setting that differs from the fitted hardware. Physical pressure behaviour needs separate supervised validation. |
| Cut-off return correction | 3,072 native cases, six-profile combined scalar plans/full readback, stale/missing evidence and combined HTTP/demo review/backup/load tested offline | Compare the current percentage and injection count with AEB on a supported ECU. Stage/cancel both; confirm no write. With a fresh stopped-engine baseline, load a small reversible percentage/count change, verify136 uses its100 offset and137 is the direct count, and confirm106, maps and all other transients remain unchanged. Restore/verify baseline before running. Validate actual cut-off return behaviour separately during a supervised operating test; idle/readback alone does not prove it. |
| Mazda leaning | 1,536 native cases across six profiles, custom no-op preservation, complete scalar plans/readback and combined HTTP/demo backup/load/return tested offline | Compare the current native level with AEB. Stage/cancel a one-level change and confirm no write. With a fresh stopped-engine baseline, load a small reversible change within0..50, verify scalar22 and unchanged map/other transients, then restore and verify baseline before running. Only assess actual injection-strategy compensation during a separate supervised test on an applicable vehicle; do not infer tuning quality from idle or successful readback. |
| Acceleration response / idle-entry leaning | 402 native setter/getter cases, signed plans/readback and demo review/backup/restore tested offline | Compare current values and acceleration direction with AEB. Stage/cancel a five-level acceleration change and idle leaning enable; confirm6% default and explicit percentage review. With a fresh stopped-engine baseline, apply one small reversible setting change, verify116 signed byte or180 unsigned byte plus the complete configuration, and restore baseline. Confirm no map, injector, diagnostic mask or other transient changes. Assess actual driving behaviour only during a separate supervised test; do not infer calibration quality from successful readback. |
| Starting/changeover/transient behaviour | Existing basic changeover writes previously reported working; extensions queued | Validate implemented extensions and return to baseline between cases. |
| Selected-curve staged changeover | 483 native dispatcher cases,21 profile plans, owner race/readback and demo UI verified offline | On the fitted sensor configuration, compare AEB's temperature and the stored-value preview. Stage/cancel a small change, review exact Celsius and any dependent manufacturer flag, load with a fresh complete backup and verify scalar15 plus unchanged settings after restart. Restore baseline. Recheck RPM/mode/delay through the shared staged flow; do not change the fitted sensor merely to exercise a curve. |
| Injections between cylinders | 288 complete native Enter-handler cases, six-profile staged plans/full readback, custom no-ops, combined HTTP/demo backup/load/return and owner corruption tests verified offline | On a supported ECU, compare the count with AEB. Stage/cancel a one-injection change and confirm no write. With a fresh stopped-engine baseline, review/load, inspect any226/word0 reset disclosure, verify the complete vector with unchanged words1/3 and other changeover settings, then restore/verify the original count/control before running. Assess actual sequential changeover separately in a supervised test; do not infer physical cylinder order or timing from this count. |
| Warm start | 153 native temperature cases, eight flag transitions, capability gates and21-profile planning/readback tested offline; demo review/backup/load tested | Compare the option and threshold with AEB on the fitted sensor configuration. Stage/cancel enable and disable and verify the60°C threshold reset appears in review when it changes. With a fresh stopped-engine backup, apply one reversible change and verify192 preserves all neighbouring bits and Flag4 while195 matches the selected gas curve. Restore baseline. Only during supervised vehicle validation, assess an actual warm restart under the configured conditions, then restore and verify baseline. Confirm threshold editing follows194/byte10/mask32 availability. |
| Startup diagnosis configuration | Eight native flag cases, four capability cases, offline plans/readback and demo backup/load/return tested | Compare AEB’s startup diagnosis option on the fitted ECU; confirm194/byte7/mask32 availability. Stage/cancel and verify no write. With a fresh baseline, apply a reversible toggle and verify192 plus the complete configuration. Confirm all other flag bits, detection/response masks and thresholds are unchanged. Restore baseline. Separately observe the actual startup check behaviour during supervised vehicle validation, without treating a successful write as proof of the firmware behaviour. |
| Master diagnosis | Eight native resets, profile descriptor parity,21-profile complete reads/readback and demo disable/enable/original-backup lifecycle tested offline | With a fresh stopped-engine backup, stage/cancel the master toggle and inspect the reset disclosure. Disable and verify3/28/31, preserving all other flags, action columns3/4, fault29 and thresholds81. Read/save while disabled and confirm other configuration editors remain available. Re-enable and verify the installed legacy masks, then restore/verify the original complete backup including custom masks. High-temperature diagnosis may become hidden because the default mask disables that check; its threshold must remain unchanged. Validate actual firmware detection behaviour separately, without deliberately clearing faults. |
| Other diagnostic configuration | Installed per-fault editing events proven inert; additional product profiles pending | Validate implemented settings separately from deliberate fault clearing. |
| Petrol/gas overlap |606 native conversion cases, captured109 availability, staged/owner and demo restore checks pass offline | Compare the current seconds with AEB. Stage/cancel a single0.02-second step and confirm no write. Review and load a small reversible change with a complete backup; verify109 and the complete configuration, then restore baseline. Confirm other changeover settings remain intact. Assess physical changeover behaviour separately; readback alone does not establish a suitable overlap. |
| Start & Stop adaptation |192 native flag transitions,512 capability cases, simulated full load and backup/readback failure checks; UI verified offline | Compare the stored option with AEB and the vehicle equipment. Stage/cancel a toggle and confirm no write. For a reviewed reversible protocol test with the engine stopped, retain a complete backup, change only this flag, verify192 (including neighbouring bits and Flag4), then restore the original before running. Do not treat an ECU capability bit as evidence that the vehicle has stop/start equipment or infer physical behaviour from successful readback. |
| Bank 2 correction |492 complete native Enter cases and3,072 signed getters; original nonuniform backup, signed load/restore and failure checks pass offline; UI reviewed | Compare the current value/curve with AEB. Stage/cancel a one-level change and confirm no write. Review every changed point when replacing a nonuniform curve. With a complete original backup, load a small reversible change, verify all12 signed158 values and the complete file, then restore the original curve. Verify neighbouring injector/engine/sensor settings. Assess physical bank balance separately; protocol readback does not establish the correct fuelling level. |
| Extra-injection filtering | Native controls and twelve profiles recovered; coupled drafts, native timing codec, independent availability, inactive/sibling preservation and backup/race/readback tests pass; UI/demo reviewed | Compare current sensitivity, cut and displayed times with AEB. Stage/cancel both toggles and confirm no writes or inactive timing reset. Review a small reversible time change with a complete original backup, load and verify155/index1,156 and full readback; confirm155 words0/2 and192/Flag4 remain exact. Check cut mode suppresses sensitivity controls while preserving the stored filter flag and time. Restore the original configuration and compare MAP mode/calibration, Flag2 and fuel-state semantics. Physical filtering/mixture behaviour requires separate assessment; readback is not proof of a suitable setting. |
| Automatic calibration | Legacy control/outer-completion, capability predicates and DLL serialization recovered; Internal basic owner tested with backup, cancel, reconnect and double readback;256 native fault masks,1,024 product/detail routes and wire evidence recovered. UI/storage, demo browser flows and race checks verified offline; physical command/reply validation pending | Test only an established workflow with its documented prerequisites and completion/restoration evidence. The retained fitted-ECU capture already shows217/233 unavailable. Before a supervised basic run, retain the canonical negative217 reply and fresh complete194 evidence in both preflights. On a profile providing217, require all ten bytes; bit0 set must reject basic calibration even when other bits are set. Malformed or conflicting data must block Start. Advanced checkbox/handler branches and Reset/Restart/Force-finish frames are recovered offline. Its post-command refresh writes233, whose six region requirements are recovered but whose opaque tail/persistence remain unverified. A separate fresh ten-byte233 snapshot is required; a core .ml8 backup does not preserve it. Advanced commands are not part of fitted-ECU testing while these records are unavailable. For a supported profile, do not exercise advanced commands until runtime preservation and the collection/completion/cancellation lifecycle are implemented and separately reviewed. Confirm complete baseline/backup, progress and explicit cancellation. During collection, navigate to Live: confirm petrol/gas timing traces and RPM keep updating, the calibration instruction and Stop remain available, and an enabled recording contains raw samples from that interval. Verify genuine gaps during reconnect/readback rather than synthetic points. Check that cancellation does not claim baseline restoration. For completion, retain before/after files, stable raw readback and action audit. If bit80 occurs naturally, retain its raw detail and unclassified message; the installed product disables nozzle-size interpretation. Do not induce a fault to test this or infer physical mixture quality from successful protocol completion. |
| Injector heating |768 native toggles,30,231 native parameter cases, access-limit/peak-visibility routes, typed exact-target review, fresh capabilities and owner/HTTP backup/load/return/failure tests verified offline | Compare enable, threshold and measured pulse values with AEB. Stage/cancel an enable/parameter draft and confirm no write; verify pulse inputs remain inside their disclosure and stored threshold previews agree with a fresh AEB read. With a fresh stopped-engine original backup, review/load a small reversible supported edit, verify complete192/219/231 plus unchanged siblings, injector identity, sensor selection and all other configuration, then restore/verify the original before running. Confirm unsupported/advanced or unavailable parameter contexts withhold editing. Do not infer physical heating suitability or thermal behaviour from successful protocol readback. Advanced241 and valve preactivation are not advertised by the retained fitted capture and are not enabled by this legacy editor. |
| Valvetronik / MultiAir | Native independent flags,10 capability cases, accepted/rejected handlers, backup/race/readback and demo flows verified offline | Compare flags with AEB; advertised support does not establish fitted engine hardware. Stage/cancel both options and confirm no write. With the engine stopped and a complete original backup, review/load a reversible flag change, verify all192 bytes plus unchanged RPM, injector and timing settings, then restore the original before running. Confirm full finalisation/reconnect/readback; do not infer physical adaptation suitability from successful protocol verification. |
| Gas-level sensor | Native presets,2048 scale conversions, Confirm guards, installed DLL/dropdown/capability evidence, five complete-file profiles, owner failure tests and visual demo load verified offline | Compare the fitted selector name and displayed Reserve/1/4/2/4/3/4 values with AEB. Stage/cancel a custom-type or preset choice and confirm no write. Review preset resets explicitly; use a complete baseline for a reversible supported edit/load/readback/restore, checking all36/37 bytes and untouched settings. Restore the fitted selector/thresholds before running. Do not change actual wiring or infer tank-gauge accuracy from protocol readback. MIN/MAX/FIND has a separate physical check below; full-tank recognition is capability-gated (see its separate check). |
| Camshaft RPM | Static byte249 binding and coupled scalar20 route recovered; fitted194 capability clear and canonical249 unavailable retained | No camshaft write test on this fitted ECU. Preserve canonical unavailable data; never substitute the saved default0. Other hardware requires fresh positive249/capability and complete coupled-workflow evidence before editing. |
| Level endpoint capture / FIND |192 native captures,528 FIND cases; owner/HTTP/demo capture, linked backup, reviewed load/clear, races and visual workflow verified offline | Use the fitted custom sensor only, with a complete baseline plus original18 sidecar. Compare raw live/empty/full counts with AEB. With the engine running on petrol, capture one endpoint only when the tank is physically at that state; verify the other byte and all thresholds remain unchanged. Capture the other endpoint at its actual tank state in a later session. Review the four calculated thresholds and the explicit reference clear, load and verify37 plus18=0 and the complete configuration. Confirm capture rejects stopped/gas-on conditions without writes. Do not fabricate endpoint values or treat a small/reversed span as success. Preserve the original sidecar; automatic endpoint restoration is not exposed. Assess gauge accuracy separately over actual tank states. |
| Full-tank recognition |48 native flag transitions and256 visibility cases; typed read/edit/review, exact vector plan, owner race/failure checks, HTTP/demo backup/load/return and visual review verified offline | The retained fitted194 lacks this capability and250 is unavailable, so do not test on the fitted ECU or force the control visible. On a separately supported ECU, compare the measured setting with AEB; retain a complete baseline, stage/cancel a toggle, then review and perform a reversible change with verified250/Flag5+Flag6 readback and return to baseline. Confirm192, selector/thresholds and18 remain untouched. Actual recognition during refuelling needs a separate observed tank-state test; successful protocol readback does not establish gauge accuracy. |
| Injection strategy / turbo | Three installed choices,30 injector reset models, native cylinder matrix, staged UI/review and original custom-map backup return verified with demo and simulated transport; source races, bad ACK and corrupted readback covered | Compare current strategy/turbo with AEB on a matching supported profile. Retain a fresh complete baseline with its custom map, stage/cancel a strategy change and confirm no write; inspect the complete grouped map/axis reset. In a supervised stopped-engine protocol test, load a reversible change, verify flags3/192, factory state188, every available reset field and the full reconnect/readback. Confirm injector identity, engine count, RPM axis and level references18 remain intact. Restore the ORIGINAL saved baseline through the file loader and verify the original custom map, not merely the original strategy label, before starting the engine. Separately test turbo-only review/load/return and verify no map changes. Unknown/unavailable flags must never appear as measured Sequential/Off. Other profiles and grouped-MJ modes remain unavailable; successful readback does not establish tuning or hardware suitability. |
| OBD features | Deferred at the user’s request | Outside this goal; no OBD validation required for completion. |

After tests, reread the complete configuration, compare with the baseline, retain
all outcomes and disconnect normally. Goal completion requires actual evidence
for implemented vehicle cases; offline/demo results do not substitute for it.

## Valve preactivation — supported ECU only

- On the retained fitted profile, confirm there is no editable valve-preactivation
  row: its saved Flag1 bit is not capability evidence.
- On a model38 ECU advertising194 byte16 mask04, save a fresh backup, record the
  original state, review one reversible toggle in Gas changeover and load it.
- Confirm a named On/Off comparison, successful complete readback, unchanged
  timings/calibrations and a durable original backup. Return to that backup and
  confirm the original state. Do not substitute a direct valve actuation test.

## Advanced injector heating — supported ECU only

- Confirm the retained fitted ECU continues to show legacy pulse settings; do
  not infer advanced support from the existence of241 fields in a saved file.
- On an ordinary2560-timebase ECU advertising194 byte10 mask02 and heating bit6/01,
  read a fresh configuration and save the original backup. Confirm the Heating
  parameters disclosure shows peak, hold, gas temperature limit, minimum petrol
  time and maximum gas pressure; the shared threshold remains separate.
- Review one small reversible change at a time, then the coupled parameter edit.
  Confirm named units,2°C gas-temperature steps, the peak limit derived from74,
  complete readback and unchanged legacy pulse/bank settings. Return to the
  original backup. Record ECU identification and capability evidence.
- Physical heating behaviour and alternate firmware/product profiles remain
  unvalidated; no new injector or valve actuation test is implied by these edits.

## Monofuel, priming and starting filter — offline implementation complete

- Native routing, parameter codecs, fresh evidence gates, review/backup/verified
  restore and original-return simulation are complete. Physical validation remains.
- Validate the distinct Monofuel mode on an appropriately
  configured vehicle, preserving ordinary RPM/delay/temperature and inactive
  limits. Verify all ten parameters, timer quantisation, selected temperature
  codec, named comparison, original backup and exact readback/return.
- In Diagnostics → Emergency starts, compare the live used count78 with AEB.
  If nonzero and a reset is intended, use Reset count and verify zero in both apps.
  Check the retained original count/audit, unchanged allowance213, fault bits,
  operating hours and metadata53 siblings; only its manufacturer bit may clear.
- Check the independent reset with recording off and with recording on/replay.
  Loading a configuration must not reset the count. The reset does not prove
  emergency-start operation or grant additional allowed starts.
- Fault clearing also resets used starts as AEB does; its button states both
  effects when the measured count is nonzero. Confirm both results separately.

## Remaining petrol extensions — research in progress

- Partial petrol is implemented offline. Compare its initial On/Off state and
  high-RPM fuel mode with AEB. Turn it Off from Petrol/Contribution and confirm
  review includes Gas defaults (8500/9000rpm, zero contribution,30ms threshold).
  Load only after review; verify AEB/raw readback and original custom backup return.
- Repeat from already-selected Gas with custom thresholds: changing only partial
  petrol must preserve the existing RPM/timing words. Enabling it must preserve
  the current mode. Check timing siblings160/0 and160/2 and idle settings.
- Test physical high-RPM behaviour separately under an appropriate vehicle test;
  successful stored settings/readback alone does not establish fuel operation.
- Minimum-gas-time fallback now has a staged checkbox. Confirm initial state,
  review its named change, load and compare192 bit15 and all sibling bits/Flag4.
  Verify original backup return. The fitted194 byte8 bit1 is advertised; a stored
  transaction does not itself prove temporary petrol operation at low gas time.
- The two additional160 timing inputs remain unlabeled and are not exposed.
  Advance sequence remains a separate coupled workflow; no standalone flag edit
  is offered. AEB checkbox visibility must not be confused with firmware support.
- Extended delay445 requires an advertised compatible protocol/profile and its
  independent backup/readback path; it is absent from the captured legacy ECU.

## Petrol injection filter — staged editor

- Read the ECU and open Corrections → Petrol injection filter. Compare all12×12
  displayed cells with AEB, keeping row/column order and shared RPM61 headings.
- Compare time headings114 (ms), release115 and maximum injection time152/6
  (AEB precision0.02ms). Do not assume the unitless cells are percentages.
- Open a saved configuration and compare Before/After values with the live read.
  Confirm unavailable filter replies do not expose exporter defaults as live data.
- Stage one cell, one time heading, one release point and maximum time. Check
  named review, native stored-time preview, exact original backup, full readback
  and AEB display agreement. Return to the original backup and compare every field.
- Test invalid/missing input and time-heading collisions; Review must be disabled.
  Check selecting bottom-row cells keeps the value input and Review/Cancel visible.
- Confirm untouched113 cells,114/115 siblings and all seven other152 words remain
  exact. Separate stored-value validation from physical injection behaviour.

## Calibration settings

- Under Calibrate → Calibration settings, compare RPM150, water-temperature144,
  tolerances145/0 and147, and151 step/check counts with AEB. On the retained fitted
  profile122 is unavailable; Safety time must stay absent from live data.
- Stage a small RPM/temperature edit. Check the stored-temperature preview using
  the selected gas-sensor curve (for example46°C may display47°C after storage).
  Review, load with an original backup, read back in both apps, then restore the
  backup. Confirm the calibration instruction target follows the loaded RPM.
- For default gas time, retain all16 original143 words. Use Set all to replace
  the eight LPG points, review each point, and confirm the CNG column is exact.
  Verify nonuniform original points return from the backup; an unchanged rounded
  uniform time must preserve its original raw word.
- Verify145/1 and151 siblings, unavailable-read gates and no calibration start
  from editing/loading settings. Start calibration stays disabled while editing.
  Physical automatic calibration remains a separate deliberate test.
- Nozzle limits219/2 and219/3 remain preserved; no nozzle workflow is offered
  from their read availability or the installed false product gate.

## Manual calibration corrections

- Open Calibration map → Adjust by load and compare its4×2 load/idle levels with AEB.
  Preserve all13 stored84 rows and all16 signed149 slots in the original backup.
- Stage a small adjustment, review the actual K changes and matching149 level,
  verify complete readback, and return to the original backup. Check extra stored
  row13 and unselected149 columns; do not assign them cylinder/bank labels.
- Keep saturation, ±53 overshoot and opposite-adjustment noninvertibility checks
  in offline fixtures. Restore actual vehicle settings from the saved original;
  opposite arithmetic is not an undo. Physical adjustment behaviour remains pending.
- The acceleration minus/plus controls are already in Transient response and use
  scalar116. They must not be confused with the whole-table149 correction arrows.

## Selected-region map steps

- Edit map: drag a small rectangle, Shift-click an opposite corner, then select
  all. Check highlighted cells, range labels and selection count. Single-cell
  selection must retain direct numeric entry; Cancel must discard all edits.
- Use a small step away from numeric boundaries. Review exactly the selected84
  cells, load with an original backup and verify in AEB. Confirm149 load levels,
  axes, extra stored row13 and every unselected cell stay exact. Restore the
  original backup and compare the complete configuration.
- Keep unsigned underflow and saturation/repeated-step checks in offline fixtures;
  do not use boundary experiments on the vehicle. Missing/inapplicable profiles
  must retain the existing map-editor gate.

## Calibration-map axes

- Compare all12 RPM and12 petrol-time points with AEB's cell-centres dialog.
  An unchanged rounded time must preserve its raw word. Verify Review/Cancel
  remain reachable while scrolling through the point table.
- Stage one small RPM and one time change. Review the actual stored time and
  named points, then load with an original backup and verify both apps. Restore
  the original backup and compare every field. Check55/61 siblings, all13 K rows,
  all149 slots and113 filter values remain exact. Filter RPM headings share61.
- Check blank, fractional RPM, out-of-range and colliding/reversed points disable
  Review. Keep zero/quantisation boundary experiments in offline fixtures.
- In Space evenly, fill RPM and time separately, check the generated twelve
  points against AEB, refine one point, then Review. Refilling must replace only
  the selected axis. Compare both grouped lists in numeric order before loading
  with an original backup; return to the original and compare every field.
- Identical generation must leave Review disabled. Test invalid maxima and low
  generated RPM boundary values offline. This spaces axis points; no K regridding
  or alternate-map assumptions are introduced.

## Factory calibration reset

- Read and save a fresh complete original configuration. Compare the current
  injector type/strategy with AEB before staging Reset map. This is a factory
  calibration operation; do not substitute a constant-K fill or inverse edits.
- Check review includes the actual factory K/axis/related-setting differences,
  including extra stored row13 when changed. Verify no strategy, turbo or injector
  identity change is proposed. A read-only/unsupported profile must not expose it.
- Deliberately load only as part of the agreed stationary calibration test, using
  the automatic original backup. Read back in both apps, then restore that exact
  backup and compare every field. Keep factory-reset behaviour separate from
  subsequent engine-running calibration checks.
- Confirm the verified recording contains “Calibration map reset”. Check rejected
  or prepared operations do not appear as successful resets. The software-code32
  special resource path remains unoffered pending independent evidence.

## Map K factor

- Compare the current Map K with AEB. Retain the original188 byte; arbitrary
  bytes must appear Custom and remain exact on opening/cancelling the editor.
  The four nominal choices use128/85/64/51, not direct decimal-byte scaling.
- During the deliberate stationary calibration test, stage one agreed setting,
  inspect the named comparison and load with an original backup. Verify in both
  apps and restore the original backup, including a nonstandard original byte.
- Confirm all map rows, axes,149 levels, flags and metadata stay exact apart from
  the established programming date. Distinguish stored-value agreement from
  subsequent engine-running/fuelling assessment.
- Missing/stale188 must not offer a live edit or partially load a file. Check
  review focus and disabled Review when Keep custom/current standard is selected.

## Correction-map display

- Read the ECU and compare the12×6 correction grid against AEB's “Mappa
  correzioni”, including negative values, paired RPM headings and time headings.
- Save/open the complete configuration and confirm exact signed values persist.
  Compare it with another saved snapshot: verify Before/After/Changes, and that
  different axes disable subtraction. Read ECU must refresh the snapshot.
- Confirm the K map remains independent and switching views performs no writes.
  Petrol contribution208 and wider correction-map access roles remain pending.
- With the original complete backup retained and the engine stopped, compare
  standard-role Set/Add/Change by % results with AEB on a small selected region.
  Stage/apply locally and cancel first, confirming no ECU change. Then review a
  small reversible correction, verify only the intended235 row bytes and the
  explicit manufacturer marker change, load/read back and restore the ORIGINAL
  complete backup before running. Confirm untouched custom signed values,
  K/axes/manual levels/bank corrections and sibling bytes remain exact. Reversed
  arithmetic is not a substitute for restoring the original backup.

## Gas-temperature changeover and pending sensor modes

- The compound gas-temperature changeover editor is ready for validation. Compare
  AEB's source checkbox and dependent thresholds/axes with a fresh ECU snapshot.
  Stage/cancel first, then review a reversible change with an original complete
  backup. Verify serialized dependencies117/81/92/47, untouched bank correction
  and all unrelated bytes; restore the ORIGINAL file before running. A flag-only
  success does not validate the mode migration.
- Engine-source102 was unavailable in the retained capture. Establish native
  applicability and actual sensor wiring before testing engine mode. Positive
  calibration138/139 alone is insufficient. Resolve the158 legacy axis alias and
  custom-grid serialization before exposing that workflow.
- The pressure selector's fourth0x2010 combination and internal/source bit0x08
  need their own compatibility and live-reading checks after implementation.
