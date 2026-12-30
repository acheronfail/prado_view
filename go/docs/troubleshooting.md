# Prado View troubleshooting work

Status: active, tracked within the existing telemetry/client goal. The goal
service permits only one unfinished goal per chat. The preceding progress is
committed as `fae1ef0`; this document and subsequent work are a new milestone.

## Manual reviewed

[AEB software manual, ISW 6.1.3 CAD, Rev.120313-0](https://lpgautosupplies.co.uk/wp-content/uploads/2021/03/AEB-SOFTWARE-MANUAL.pdf)
is an AEB-authored manual hosted by a supplier. Its version predates the local
8.0.0.33 EXE. A matching 8.0 manual was not located. Procedures identify desired
behaviour; the installed binary and ECU capabilities must establish commands.

Relevant procedures, paraphrased:

| Printed pages | Task |
| --- | --- |
| 4 | Check interface and ECU power when connection fails. |
| 18 | Establish healthy, warm petrol operation; compare petrol injection times or available OBD trims across fuel changes at steady load. |
| 27–29 | Record signals and inspect pressures, temperatures, timings and event markers. |
| 30 | Inspect injector input signals, substitute petrol for selected gas injectors, inspect/reset faults, and review fuel operating hours. |
| 31–34 | Check prerequisites before calibration and save configuration. |

The manual also distinguishes diagnostic enablement from clearing errors and
describes startup diagnosis. Gas-pressure readings are differential. A channel
input error concerns signal acquisition, not proof of a mechanically bad injector.

## Product goal

Make common investigations executable from a small **Checks** entry alongside
the live charts. Each check has one purpose, an obvious next action and a concise
result backed by recorded evidence. Preserve the current uncluttered recording
workflow. No permanently expanded maintenance dashboard or generic settings grid.

### Milestone 1: fault and injector evidence

- Recover diagnosis polling, fault masks/names, per-channel input status and
  operating counters from the installed EXE. Compare with the existing capture.
- Add typed reads/decoders, keeping unknown bits and raw replies. Zero timing
  while stopped or in cutoff must not become an injector fault.
- Introduce a focused check view with available channel evidence and ECU faults.
  Distinguish unavailable, not assessed, active and stored evidence where the
  protocol supports those distinctions. Never manufacture an “all OK” result.
- Completion: reproducible native evidence, fixture decoding including malformed
  and unavailable responses, PTY acquisition and one visual pass of relevant
  states. Exact Go-to-car correspondence remains a separate hardware gate.

### Milestone 2: injector substitution

- Recover the complete read/modify/write operation, channel mask, capability
  conditions, acknowledgement and status readback. Keep all serial commands on
  the acquisition owner's queue; do not race a second client against polling.
- UI: select one available ECU channel, **Run on petrol**, **Restore gas**, result
  and a small before/after RPM/timing comparison. Use ECU channel names until
  physical cylinder mapping is supplied. This tests substitution, not fuel cut.
- Record start/end actions and readings in the session. Explicitly restore and
  verify the previous mask when ending/cancelling or closing a connected session.
  On lost communication, report restoration as unverified; never claim a lost
  serial connection restored an ECU actuator.
- Completion: exact command fixtures, unsupported-capability rejection, readback
  mismatch, cancellation/disconnect/close tests, followed by supervised hardware
  validation. Hardware controls stay unavailable for unproven profiles.

### Milestone 3: compare fuels and inspect supply

- Capture separate petrol/gas intervals and compare the *petrol* timing channels
  under similar RPM and manifold-pressure conditions. Reject transient/mismatched
  intervals and missing channels. Present measured differences, not a universal
  pass/fail threshold or an automatic calibration instruction.
- Add a focused pressure/temperature view with gas-change events. Use supported
  context conversions and omit invalid/out-of-curve sensor measurements.
- Prefer OBD trim comparison only after its availability, units and polarity are
  established for the connected ECU; keep unsupported values absent.
- Completion: synthetic matched/mismatched interval tests, gas-off/cutoff cases,
  recording replay, and a visual pass. Real running comparisons require the car.

### Milestone 4: maintenance actions

- Show ECU gas/petrol counters after recovering their units and rollover.
- Recover fault clearing separately from counter resets. Save diagnostic evidence
  before a deliberate clear action and read status afterwards. A cleared fault
  does not imply a repair. Avoid exposing destructive resets as routine buttons.
- Offer configuration backup only once completeness and file compatibility are
  established; the current read-profile dump is not yet a restore-ready backup.
- Calibration editing, firmware, emissions emulation and automatic fault erasure
  are outside these troubleshooting milestones.

## Efficiency and validation

Work one milestone at a time. Keep raw evidence addresses and the next unresolved
question in the research checkpoint. Reuse existing captures and PTY tooling;
do not reconnect the car for offline questions. Run changed-package tests first,
then one final relevant integration pass. Repeat visual checks only for changed
states, and stop an unreliable automation approach after two failed attempts.
Do not rerun the full build/test/visual matrix without a code change or new risk.

## First research result

`research/diagnosis_methods.py` reproduces published event method candidates
from DFM names and PE method-table records without running AEB. Timer names are
not globally unique; retain all candidates and associate the diagnosis table by
the surrounding unique handlers. For the hash documented in `protocol.md`:

| Diagnosis handler | Preferred VA |
| --- | --- |
| TimerTimer | `0x4a700c` (entry `0xb77390`) |
| TimerTempiTimer | `0x4a7158` |
| ImageOffClick | `0x4ab5b0` |
| ImageOnClick | `0x4ab67c` |
| ButtonAzzeraErroriClick | `0x4a91f0` |
| ButtonAzzeraTempiClick | `0x4a9290` |
| CheckDiagnosiClick | `0x4ab014` |

The 3-second timer reaches `0x4a9404`; fault retrieval reaches `0x5056b4` with
five group indices. That getter reads byte vectors from identity table record
29 or 57 depending on object flag `+0x3d1`. Group bytes are tested as eight bits
each by the list renderer. Fault meanings and gate initialisation remain open.

The Off/On handlers read/modify/write record 172 with type flag `0x200`, OR'ing
or clearing the clicked component's Tag mask. They have capability/type gates
before reaching the write. Do not infer support from the manual alone, assume
Tag masks equal physical cylinder numbers, or expose a generic arbitrary write.
Next question: recover those gates, DFM Tag masks and the write helper's exact
wire encoding, then validate the fault vector against captured record 29.

## Progress: diagnosis view implemented

The first read-only slice is implemented: profile-specific three-second polling,
fault names and unknown bits, conditional injector masks and gas override status,
raw JSONL evidence and validated replay, plus the compact Checks panel. Zero
timings do not generate fault flags. Older recordings show diagnosis unavailable.
Go/vet/race/frontend checks and PTY diagnosis integration passed; browser passes
covered compact/desktop layouts and simulated faults/overrides. This does not
finish milestone1: remaining status semantics are open.

The initial capability conclusion was incorrect: the wrong jump-table entry
was read. Direct PE pointer decoding now proves feature27 tests first-word bit5,
which is clear in captured2480; scalar21=02 also meets the original app's gate.
The captured profile passes this check. Evidence and corrected command addresses
are in `protocol.md` and `research/injector_control_evidence.json`.

Operating counters are now decoded, polled and shown inside Checks. Native
evidence establishes scalar59/60 in20-minute units and element86[0]/[2] as
seconds remainders. Captured replies decode to1318h22m gas and882h36m petrol.
Tests cover remainder boundaries, word-overflow widening, duplicate indexed
reads, missing components, PTY wire requests and replay. The native Mac visual
pass verified the compact counter display with explicitly simulated totals.
ECU rollover/reset history and actual service intervals are not inferred.

## Progress: fuel comparison implemented

Checks now includes one Compare fuels action. It operates on the retained
history, including reopened recordings, and compares the petrol timing channels
across fuel modes. It returns the selected timestamps, sample counts, RPM/MAP,
per-channel means, differences and percentages. Results reset on a new session.
The engine must be warm; the tool does not certify engine health or warm-up.

Implementation filters (engineering choices, not AEB pass/fail limits):

- At least5 seconds and6 samples per period; ignore the first2 seconds of each
  fuel segment, reject backwards timestamps and gaps over1 second.
- At least400RPM; positive finite manifold pressure and petrol timings, plus
  positive gas timings during gas operation. All available channels must agree
  within and between the selected periods; missing channels are not discarded.
- Within a period: RPM range <=max(50RPM,5% of mean), MAP range <=0.03bar,
  and each petrol timing range <=10% of its mean.
- Between periods: mean RPM withinmax(50RPM,5% of petrol mean), mean MAP within
  0.03bar, reducer-temperature means within5C when both are available.
- Diagnosis is required, with known zero override and no reported faults.
  Fault evidence may be at most5 seconds old or1 second later than the timing
  sample (diagnosis follows timing packets in a sequential serial poll).
- Prefer the latest usable gas period, then the petrol period closest in RPM/MAP.
  Show measured differences without lean/rich labels, automatic K-map changes
  or universal tolerance colours. Scope is the retained9,000-point history.

Go tests cover known6-channel changes, correct signal selection, invalid data,
cutoff, overrides/faults, stale evidence, missing/mismatched channels, transient
conditions, gaps, API/session provenance and input immutability. PTY integration
checks the comparison endpoint on acquired data. Raw simulated JSONL replay
through the actual server produced the expected~0.30ms change; the UI pass
verified results, session reset and insufficient data. No running car comparison
has yet been made. Actuator work remains open.

## Progress: sensor charting implemented

The chart title now selects Injector timings, Pressure, Temperature or Battery.
Each view reuses the existing time window, pause/resume and inspection controls;
signal toggles keep the screen focused. Pressure labels distinguish gas above
manifold from manifold pressure. Temperatures use supported calibration context;
extrapolated/unavailable values are omitted. Inactive readings remain gaps, with
valid zero and negative-temperature values preserved. Hover details show the
historical fuel mode. These are reported ECU values, not independent sensor tests.

CSV adds manifold pressure, reducer/gas temperatures and battery columns after
the existing timing columns. Export recomputes raw evidence, preserving blank
values for inactive/unavailable new sensor fields. Tests cover gaps, missing
values, zero, negative temperatures, nonfinite data, and deliberately altered
cached export values. Go GUI tests/vet, frontend checks/tests and PTY acquisition/
export/replay passed. A visual pass covered all4 views, toggles, pause/resume,
injector regression and a560px compact layout. App rebuilt; no real-car I/O.
Actuator path recovery and independent hardware validation remain open.

The injector-mask command/ACK foundation is now implemented internally and
tested with fixed vectors and all echo modes. No UI action invokes it yet.
Next milestone2 work: queue actions on the acquisition owner, validate current
fuel/RPM/channel availability and baseline mask, verify readback, restore with a
bounded lifetime, record actions, and surface unverified restoration on link loss.
Then add one-channel controls and simulator coverage. No real-car writes so far.

## Progress: bounded injector checks

The acquisition session validates fresh capability, fuel, RPM, selected channel
and zero override baseline before writing record172. It verifies readback,
restores after20 seconds or on fuel change/close, and refuses to reuse a failed
stream. A lost acknowledgement leaves the override potentially applied and
restoration explicitly unverified. A wrong selection readback triggers rollback.
Existing nonzero overrides are refused rather than overwritten.

The controller now owns a bounded action queue. HTTP requests never access the
serial client, and recording tokens prevent stale clicks acting on a new session.
JSONL includes typed injector_action records, including failed starts and close
restoration. Reopen/export preserves evidence; telemetry CSV and CLI reports skip
validated action records. Restoration errors take precedence over earlier serial
errors. Demo supports the same controls and simulated timing/mask changes.
Targeted race tests cover owner integration, stale sessions, close evidence,
lost-link reporting, replay/export, action-only files and demo HTTP/expiry.

The UI adds one selector and Run on petrol, replaced by a countdown and Restore
gas while active. Physical car validation and channel wiring mapping remain open.
No actual ECU writes have been sent by Go. Fault clearing is not yet exposed.

## Progress: fault clearing

Recovered the Clear Errors handler's five zero byte-element writes to normal
fault record29, its intermediate rereads, and trailing scalar78=0. The separate
operating-time reset writes59/60/86 and remains unexposed. The session supports
only the captured identification, rejects active overrides, requires a durable
before-clear evidence callback, logs per-write ACKs and rereads diagnosis. Lost
ACKs stop the stream without retrying; retained events distinguish incomplete
clearing from acknowledged completion. Before/after labels are recomputed from
raw parameters when reopening recordings. Current faults may recur immediately.

The UI has one Clear faults button and a Before clear disclosure. The demo seeds
a gas injector signal fault after ten seconds and retains cleared history.
Focused race tests cover fixed wire frames, malformed replies, rejected profiles,
active overrides, failed evidence saves, link loss, recording/replay/export and
unchanged hours. Hardware validation remains pending; no Go car writes so far.

Fault-clear visual pass verified the reported simulated gas-injector fault,
cleared current status, saved Before clear disclosure and unchanged operating
hours. Native macOS app rebuilt/ad-hoc signed, signature verified, and existing
PTY read/record/replay regression passed. This does not validate ECU writes on a
vehicle. Proof: gui-fault-clear-demo.jpg.

## Progress: timeline annotations and completion audit

Charts now mark observed fuel-mode changes, verified injector actions and fault
clearing. Labels are kept apart, windows/paused views bound the events, and gaps
do not receive invented fuel-switch timestamps. Action markers indicate request
time rather than individual ECU actuation cycles. Pure frontend tests cover
mapping, gaps, bounds and rejected/prepared actions. Browser verification covers
fuel/clear markers on timing and pressure views, drag zoom and live resume.

The requirement/evidence audit is in validation.md. Its remaining software item
is the small before/during RPM/timing result planned for injector checks; live
values and raw evidence exist, but that result has not been implemented. Hardware
and native Windows/Linux runtime validation remain separate open gates.

## Progress: injector-check result

After verified restoration, Checks shows mean RPM and the selected channel's
petrol/gas timings before and during substitution. Baseline uses the two seconds
before the action; the during interval excludes the first second and waits for
fresh diagnosis to confirm the exact selected mask. Each interval needs at least
five readings spanning one second, chronological gaps no greater than one second,
running gas mode and valid selected timings. A zero gas pulse during substitution
is retained. Baseline RPM must be steady; manifold pressure must stay within0.03bar
per interval and between their means. Stale/mismatched override evidence, selected
petrol input errors and MAP faults prevent a result. Coverage must reach within
0.5s of selection and1s of restoration. These are tool filters, not AEB tolerances.

The result is observed means, not a causal conclusion or injector pass/fail test.
It uses retained history; recording replay recomputes raw data before analysing.
Tests cover exact means, short/missing/unsteady intervals, link/fuel/mask changes,
sequential diagnosis timing, session boundaries and deliberately altered cached
RPM on reopen. Demo now starts at steady idle and simulates a small RPM change
while a check is active. Visual proof: gui-injector-result-demo.jpg.

## Revised goal and control milestone

The user resumed/updated the goal, authorized progress commits and excluded
Windows/Linux testing for later manual checks. Required next deliverables include
byte-for-byte AEB-compatible complete configuration files and a macOS application
menu. A partial record dump does not meet the configuration requirement.

Fuel selection now implements native478498's500ms pulse/selection/release sequence,
matching captured vector3 frames and native feature4/5 masks0800/1000. Fresh reads
preserve unrelated flags, failed streams are not reused, cancellation releases an
owned pulse, and unverified release is retained/reported. Independent bank overrides
use available channels in the two native groups and restore owned masks on stop.
Labels are A/B/C and A'/B'/C', with explicit bank headings. Offline/race/controller/
replay tests and a focused demo visual pass cover the controls; no new car writes.

## Configuration backup and desktop completion

Save → ECU configuration now reads and encodes a complete fresh `.ml8` through
the acquisition owner for the guarded MODELLO_2568D legacy profile. Native factory
fallbacks cover unavailable optional records; old vehicle settings are not used
as defaults. The standalone production encoder reproduces the original AEB-saved
file byte for byte when given the independently decoded document. Complete public
synthetic fixtures cover assembly and encryption. Cancellation or read failure
produces no partial backup. Import/restore is outside this implementation.

The macOS app has standard application, Edit and Window menus and cleanup-aware
Quit. Automated/race checks and native visual checks pass. Windows/Linux testing
is explicitly deferred to the user's later manual testing. New maintenance writes
and full backup reads remain ready for supervised vehicle validation.
