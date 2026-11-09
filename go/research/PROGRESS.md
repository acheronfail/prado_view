# Research checkpoint

Active user-requested goal: finish native telemetry/read reimplementation and
useful gas ECU charts. The progress commit was explicitly authorized below;
no online changes are authorized.

2026-11-09 update: user authorized a progress commit, now `fae1ef0`. Further
troubleshooting work is tracked in `docs/troubleshooting.md`, including manual
sources, ordered milestones, validation gates and an efficiency policy. Online
changes remain unauthorized. No new branch was needed.

## Tooltip and grouped colours — 2026-11-09

Tooltip placement now uses actual uPlot/host offsets, prefers the cursor's left,
flips right when needed and clamps against chart/viewport bounds. Measured
content height handles injector versus sensor tooltip sizes. Pure placement
tests cover preferred side, flip, narrow viewport and bottom edge. Bank1 uses
blue/teal shades and Bank2 complementary copper/amber/gold; all six main line
colours exceed3:1 contrast against white. Native demo confirmed tooltip left of
the hover line with new data unobstructed. Screenshot retained at
/tmp/gasscope-bank-colours-tooltip-left.png. Svelte check/11tests/build and signed
macOS build pass. Local preview closed; no car or Windows/Linux tests.

## Independent connection and recording — 2026-11-09

Connect now starts live charts/diagnostics without a telemetry file; Record/Stop
recording queue optional file lifecycle work on the same acquisition owner.
Status live and an independent recording flag distinguish connection state.
Session tokens remain stable across recording boundaries. Stops flush/close only
the file; disconnect/window close restores overrides and releases the adapter.
Maintenance actions outside recording retain audit JSONL in actions/, including
durable pre-clear diagnosis. Configuration saves need no telemetry recording.
Legacy Start/API remains compatible with existing tests and serial smoke peers.

Full Go tests and GUI race checks pass; Svelte check/7 tests/build and signed
macOS build pass. New tests cover no live telemetry files, independent intervals
and replay calibration, selected overrides surviving record stop, disconnect
restoration audit, pre-clear audit, backup without recording, stale tokens and
record-file creation failure without disconnect. Native demo confirmed connected
charts/toggles, Record, Stop recording with continued samples and Disconnect
restoring mask0. Screenshot /tmp/gasscope-live-without-recording.png. No car tests.

## Docked diagnostics workspace — 2026-11-09

Moved Diagnostics from the app header to the chart toolbar. Desktop panel docks
right beside summary/charts; <=980px uses a vertically resizable bottom panel
and compact charts. Faults and six independent injector switches are primary;
hours/comparison use details disclosures. Panel stays mounted when hidden, so
comparison/disclosure state survives; charts retain pause, hidden channels and
zoom. Close returns keyboard focus to Diagnostics. Acquisition is unaffected.
Native visual passes refined panel alignment and compact fit; verified all six
controls, both charts, pause/channel selection and disclosure preservation.
Review screenshots: /tmp/gasscope-diagnostics-wide.png and
/tmp/gasscope-diagnostics-compact.png. Svelte check (zero warnings), frontend
7 tests/build and signed native build pass. Demo previews closed cleanly.
No vehicle or Windows/Linux testing in this UI-only revision.

## Injector-row UI revision — 2026-11-09

User clarified that the six injector channels each need an override toggle in
the last timing-table column. Replaced text status, separate bank rows and timed
selector/button UI with six independent persistent petrol switches. Shared owned
mask logic now accepts individual channels, preserves other selected bits and
restores on stop/close/fuel change. Recording validation accepts channel_override
within bank_action for backwards-compatible shared-mask evidence. No serial
protocol changes. Tests cover independent bits, absent/unknown channels, foreign
masks, lost ACK, cancellation, close restoration, endpoint session checks/replay;
full Go tests, focused race tests and Svelte checks pass. Native demo verified
six controls and independent A/A' changes; screenshot /tmp/gasscope-six-overrides.png.
New row endpoint still needs later vehicle validation.

## Supervised vehicle controls and backup validation — 2026-11-09

Completed read-only full backup (6.9s,47417bytes,34sections,2340settings), verified
using independent DLL-key decode and byte-exact production re-encoding. Fuel
petrol/gas selection and individual bank1(mask7)/bank2(mask112) petrol overrides
passed with fresh readbacks and expected timing changes; both restored to0.
671samples/7actions retained privately in captures/2026-11-09-controls. Final
petrol/zerooverride/no faults; capture stopped cleanly and native app exited. User
confirmed engine stopped, cable disconnected and no unexpected behaviour.
See docs/hardware-validation.md for exact scope. Original AEB offline file opening,
restore, timed single-injector check, clear faults and active-stop restoration
are not claimed. No production code changes were needed.

## Active revised application goal

User updated/resumed the formal goal on2026-11-09 and authorized commits at good
progress points. Source goal now covers: A/B/C and A'/B'/C' labels; intuitive gas/
petrol selection; diagnostics and independent bank petrol overrides; manual-based
troubleshooting; byte-for-byte AEB-compatible complete configuration saving; native
macOS application menu. Windows/Linux testing is excluded and deferred to the user.

Current control milestone: fresh-read fuel flag pulse preserves all unrelated bits,
uses captured500ms stages and verifies release/observed mode. Independent persistent
bank masks share the acquisition owner, reject foreign overrides, restore on stop,
and retain typed action evidence. Exact protocol, cancellation/lost-ACK, bank
independence/foreign-mask and controller/replay tests pass. Browser pass verified
fuel selection, A/A' bank labels, both overrides and independent restoration.

The control/diagnostics milestone is saved in commit `fae1f6b`.
Native macOS GasScope/Edit/Window menus are implemented and built/ad-hoc signed.
CUA verified menu entries and Quit; the launched process exited0 and app inventory
confirmed no GasScope process after final shutdown. Quit targets window closure,
preserving the Go server/acquisition cleanup path. No car writes were exercised.

Config encoder4ff4fc is implemented, with CRLF lookahead and feedback counter
retained across lines. Actual AEB saved.ml8 decode/re-encode matches all47797
bytes exactly (34sections/2364settings), SHA256
51cbc5b4782a148562a4ae81fd7daa6e74a70193cedfceb98f766321008979fa.
Reusable read-only verifier: research/check-config-codec. Synthetic decoder fixture
has arbitrary discarded lookahead; encoder emits nativeCRLF, verified against
the actual file. No private config content/key is included in fixtures.

LATEST COMPONENT MILESTONE: AutoCal runtime initializer413f9c recovered from
original nativecode with DFMform layout, actualfeature16 andselectors0/4. Evidence
research/autocal_defaults_evidence.json, generatorautocal_defaults.py. Original
8c8650 and8c8ddc nowexecute onall553(module0)/577(module4)componentdefaults, plus
exhaustiveuint16customcallbackinputs. Compressedfixture config/testdata/component_defaults.json.gz;
1124standardGoFormattercasespass,6customdefaultcasesretained. Customconversion
tableshave65375temptransitionsand656eachtime/pressuretransitions; gzipkeeps359KiB.
CRITICAL CORRECTION: StoreUserValue(obj121,defaulttrue)selectsraw/physicaloutput;
OldReadFileMode isseparateobj135readcompatflag. GoComponentFormat andDFMcatalog
corrected. Precisionquantizationimplemented. 571/577factorymatchesoldAEBfile;
remainingMODULE_VERSIONand5FreezeFrameflagsarepersistedstate,notfactorydefaults.
COMPLETE EXPORT MILESTONE: component query groups and all three native custom
callbacks now assemble into ReadDocument. Legacy0 fresh module fallback0 yields
2340 fields; both native component variants are fixture-tested. Save ECU
configuration is queued through the acquisition owner; no separate serial reader.
Transport failures stop capture, cancellation and failure leave no partial file,
active owned overrides block export. Production standalone EncodeDocument matches
all47797 bytes of the independently DLL-decoded original AEB file. GUI Save menu
and progress state are integrated; Stop remains available during saving.

Acceptance passed: full Go tests/vet, focused acquisition/config/GUI race tests,
Svelte check/7 tests/build and signed native macOS build. Native visual pass
confirmed chart/check labels, bank controls, Save menu and normal Quit; app closed.
Chart lines now break across sampling pauses; Stop remains enabled during save. Windows/Linux testing
remains explicitly out of scope. New control writes and full configuration reads
need later car validation; none is claimed here. No ECU restore is implemented.
The following older NEXT entries are historical recovery checkpoints.

NEXT: complete the native configuration serializer/schema. Full configuration export is still
incomplete. New isolated Unicorn trace covers all2364 saved key names:1787 native
save keys (noextras),577 component candidatekeys. The last105 are AutoCal→AutoCal_2
runtime renaming/dimension30 (415e7c; secondargument4), previously missed by matching
literal DFM sections. 389read observations;1750nativefields have candidate offset
joins. See research/config-schema.md and config_schema_evidence.json. The reusable
trace_config_schema.py verifies EXEhash/model, bounds instructions, intercepts OS/
wire calls, fails unknown calls, and emits no private values. Reproduction took1.5s.
This is discovery evidence, not complete value/default/conversion verification.
LATEST PRODUCT MILESTONE: config.ReadNativeFields now assembles all1787 native
fields inGo. Both privatecaptured-reply originalnativecomparison and independent
syntheticfixture pass1787/1787,326distinctqueries=324wire+2localextendedunavailable.
Public synthetic original-code fixture internal/config/testdata/native_fields.json
uses actualprotocolClient/echo/checksum inGo tests; no oldcar values included.
Schema native_model2568d.json has isolatedfactorydefaults plus separatefreshsources;
build_native_config_schema.py checks factory modes1/4+valuefileSHA, preventing stale
car/replay values asdefaults. trace --defaults-only ignores saved values except
mapshape and seeds supportedtimebase2560. Protocol0/ID/timebase/capability/defaultsensor134=0 guards.
Notesrecord27:48byteelements→64printable6bitpackedchars (510b18..510d7d). Record53
vector30:bit7 byte0=Ufficiale, bytes2..29=NULterminatedDescrizAuto. Correctedhelper
550980 coordinates:stackarg0=column,arg1=row (54189c);17missingrecord203 replies
nowcorrectnegativecapturedreads. Only2unobservedextendedqueries remainlocal/skipped.
Next required:577component fields/defaults, finalmetadata, completeSave integration.
Useful AutoCal default research breakthrough: native413f9c sets runtime defaults;
42eff8 queries purefeature16; moduleversion viaform+c4 (GetInt) selects4/30points.
Publishedfieldtable starts EXEfileoffset74f192 (fieldnameMNFLD_PRESS_THD):entries
uint32offset,uint16typeindex,uint8len,name. Formoffset6c=MNFLD_PRESS_THD(18),70=
PETR_INJ_TBP(resize30),a0=MUL_ACT(resize30),c0=CALIBRATION_VAL_1(10),c4=MODULE_VERSION.
ScalarDefaultValue=obj168double; vectorDefaultValue=obj160doublearrayptr, size4c.
413f9c calls8ccdd0(defaultvectorelementsetter) and8c945c(ValueMaxsetter). Can
emulate these on DFM component objects to recover runtime defaults without oldfile.
The native-field document is intermediate, not a complete encodedAEB file/UIyet.
New production building block: config.Document orderedINIwriter (no blanklines
between sections). Complete decoded→orderedparse→marshal→encrypt matches original
47797-byte file exactly. Tests cover order/emptyvalues/ambiguousline rejection.
Tracer --transactions now loads native defaults and capturedreadreplies (retains
only mapdimensions fromsavedshape), matching1764/1787nativefields. Remaining23
listed in config_wire_validation.json;237ACK/132NAK/19missing observations. This
does not prove eachbinding (unchangeddefaults also match). Native worddeclared134
has onebytereply: researchwidensit, needsindependentparserverification. Component
catalog now retains DefaultValue/OldReadFileMode/bounds/OnGetData/OnSetData. These
components mix raw and engineering filevalues; some callbacks bypass ordinary
SerialCode reads. Do not request all DFMcodes blindly or copy an old car template.
LATEST: Go config.Reader now implements fresh per-export caching, querycoordinates,
explicit unavailable-vs-zero, strict CA/10 continuation, fatal-stream poisoning,
cancellation and defensivebuffers; original3capturedframes regression passes.
Go ComponentFormat implements native rawinteger vs physical%g filemodes, masks,
signedwidth andrationalformula; rejectsunresolvedcallbacks. Full Go tests/vetpass.
Native replay improvedto1781/1787 withonly6metadatafields different. Capturedrecord124
elementprobe returns2bytes→signedwordvector branch; gasinverse4f65c0 noworiginalnative
withverifieddefaultADC; booleanwriteruseslowbyte. Explicit53bitx87precision resolves
defaultPrt00043=7813 (previousemulator7814); startupcontrolwordnotindependentlymeasured.
Trace --values-output optionalprivate0600, --x87-control explicit; row+columnretained.
Next product work: full schema/default/component assembly and fresh readplan under
acquisitionowner, then minimalSave action. These Go buildingblocks are not yet
connected to a complete export or GUI. Do not claim all2364freshfields are verified.
Resolve DFM defaults/sharedmasks/order/runtimevariant and metadataquery124/index1,
then implement Go freshread serializer and minimal Save ECU config UI. Do not ship
a partial dump or reuse old car values as a complete live configuration.
Config key strings are UTF16 in the EXE: OffsetMapInterno=b94b30, caller52cb6f;
ParametriTempMotore=b919c2, caller50db2f. Continue there, not by scanning the ECU.
The file encoder is now verified; full live schema/serializer and Save ECU config
UI are still missing. Breakthrough: serializer blocks use modebit2 for ECU reads,
modebit4 for INI writes. At52cc28 record120 descriptor6700 populates six object
words1e6c..1e80; at52cd2c writer4fdec4 binds them to Generale's six MAP/differential
offset/slope keys (see protocol.md). Recover other blocks by the same offset join;
4fd928 is INI integer reader,4fdec4 integer writer. Dynamic loops/defaults/branch
conditions must also be retained; do not assume the complete schema is only DFM.

## Direct vehicle validation update

2026-11-09: user connected the ECU and supervised engine start/fuel changes.
Direct Go identify and1019 telemetry snapshots succeeded (25 off,964 GUI,30 warm
gas). Native macOS six-channel charts verified on real petrol/gas data. Official
AEB capture has7567 validated transactions,0 framing rejections; 12 displayed
values in each of2 screenshots match independently selected main packets. New
vehicle_display fixture regression passes. Full evidence: docs/hardware-validation.md
and ignored captures/2026-11-09-direct/validation-summary.json.

User used AEB's toggle to select gas during official comparison; captured vector3
writes changed first flags2480→2c80→3c80→3480. These are not Go writes; semantics
remain unimplemented. Fresh calibration reads must not assume those flags are
immutable. Capture closed normally, COM1 restored exit0, final Go read closed,
user confirmed engine stopped/cable disconnected and port enumeration is[].

Remaining: Go substitution/clear hardware validation, physical wiring map and
native Windows/Linux runtime. No additional vehicle session is currently active.
No new commit has been made. Earlier blocked-audit notes below are historical;
vehicle availability was resolved for this read-only validation session.

## Current checkpoint

- Desktop GUI complete for recording/replay/export, six injector channels,
  fault/counter Checks, fuel comparison, pressure/temp/battery charts. Native
  Mac app built/signed; focused Go/frontend/PTY and visual checks passed.
- Critical correction: feature27's jump-table entry4ffd8c targets4ffe74, testing
  FIRST capability word bit5. Captured2480 leaves it clear; scalar21=02 qualifies.
  Earlier claims that this ECU fails the native injector gate were incorrect.
  The extractor now reads PE pointer/instruction bytes; factual inputs and
  method evidence are saved in research/injector_control_evidence.json.
- Injector write foundation: internal typed mask172 write,12/ac/wordLE legacy,
  13/ac/00/wordLE v2. EmptyACK530053 observed29 times for OTHER writes; no172
  writes captured. Fixed-frame/echo/fragment/checksum/rejection tests pass.
  Capability predicate regression tests explicitly catch the earlier wrong word.
- Original mapped-EXE feature27 executions now confirm16 first/second-word cases;
  captured2480/0089 returnsfalse, allowing the native handler. All previous7168
  sensor results are byte-for-byte unchanged. Fixture native_injector_capabilities.
- Session backend now implements fresh capability/timing/baseline checks,
  single-channel start/readback, 20-second expiry, cancellation/close restoration
  and ordered action evidence. Failed transactions invalidate the stream; lost
  ACK tests prove close does not retry on that stream or claim restoration.
  Targeted acquisition/telemetry/GUI/protocol tests pass. No physical ECU writes.
- GUI now queues injector actions on the acquisition owner. Start/restore/close
  evidence is recorded as typed JSONL records, retained on reopen/export, and
  skipped explicitly by telemetry CSV/CLI reports. Unverified restoration takes
  precedence over earlier timeout errors. Session tokens reject stale clicks.
- Checks exposes one channel selector, Run on petrol, countdown and Restore gas.
  Demo implements substitution, mask/timing changes, expiry and restoration;
  Go/race/controller HTTP/replay/export tests pass. Focused compact visual pass
  verifies substitution/readback labels and manual restoration; car still pending.
- Compact visual pass confirms manual/20-second automatic restoration and
  retained channel selection. Native Mac app rebuilt/ad-hoc signed and verified.
- Fault clearing recovered: record29 byte elements0..4 zero with intervening
  reads, then scalar78=0. Session gates exactID, refuses injector overrides,
  requires durable pre-clear evidence, records ACK/readback and fresh diagnosis.
  Controller queues clear on the owner; JSONL before/after survives replay/export
  and recomputes labels from raw parameters. Hours59/60/86 are never written.
- UI adds Clear faults and Before clear disclosure. Demo seeds one signal fault
  after10sec; focused Go/race/frontend checks pass. Visual proof confirms
  clearing removes current faults while Before clear retains the original fault.
  Native Mac app rebuilt/signed; original read/record/replay PTY regression passes.
- Completion audit: docs/validation.md. Chart fuel/action annotations implemented;
  frontend tests and timing/pressure browser visual passes (including drag zoom
  and resume) pass. Paused/ranged charts exclude future/out-of-range actions.
- Injector result gap closed: observed before/during mean RPM and selected-channel
  timings, verified actions/masks, continuity/freshness and matched MAP checks.
  Raw-replay test defeats tampered cached RPM. Compact result visually verified;
  demo begins at steady idle. No mechanical verdict. See docs/validation.md.
- NEXT: hardware gates below after the successful read-only vehicle session.
  No session is active; do not request vehicle time for offline analysis.
  No new commit authorized.
- External-validation blocker audit 3 (third consecutive goal turn): current app's ports command again returned [];
  host reports Darwin; native app signature verifies. No connected ECU or target
  Windows/Linux host is available for the remaining gates. The vehicle availability
  question is pending. Goal is blocked on these external validation dependencies. No additional offline software gap is identified by the
  requirement audit; do not invent new features or repeat completed test matrices.
- Hardware gates: direct Go read/official-display comparison now passed.
  Real actuator validation, physical wiring-to-cylinder mapping and native
  Windows/Linux runtime remain open; further fully warm comparisons are
  vehicle-diagnostic follow-up rather than proof of the read protocol.
- Efficiency: avoid repeated full validation matrices; test changed layers once.
  File-picker automation previously blocked for~6min despite success; use existing
  fixtures/backend tests for data work. Capture visual proof only for changed UI.

## Implemented and tested

- Native PE inspection; independent framing/echo/checksum/session logic.
- Scalar/vector/element/matrix-row/matrix-element reads, legacy extended IDs
  and version-2 banked IDs; raw diagnostic packet reads use **48**, not 08.
- Main packet 1, petrol channel timings packet 4, gas channel timings packet 5.
- Wire control-ID order A,B,C,D,E,F,G,H,I,L; uint16 LE, ffff unavailable.
  IMPORTANT: these are internal IDs, not literal harness labels. Display groups
  are 1A/1B/1C/1D/2A/2B/2C/2D/1E/2E, recovered from DFM captions/positions.
  JSON now has zero-based slot,display_group,display_channel. Physical bank/
  cylinder mapping is still not established.
- Timing scale raw*timebase/1e6 ms; timebase scalar121, app fallback2560.
- Monitor captures raw packets and each receipt timestamp, JSONL.
- Offline self-contained HTML report: timing channels, RPM, pressures, spread,
  pulse-width ratios, time window, hover, summary stats and CSV export.
- 173 declared form fields in embedded catalogue, direct/formula decoders;
  remaining custom callbacks explicitly raw. `read-field` supports declared
  scalar/vector/matrix/packet data. No write or firmware operations exposed.
- Go tests and vet pass; cgo-disabled offline tests pass. Native PTY smoke
  tests cover protocol1/2 x byte/frame/none echo, timebase and typed monitor.
- Reproducible DFM extractor: 33 real forms, one ignored literal TPF0 signature,
  zero parse errors. Generated catalogue matches checked-in metadata.
- Read inventory:321 calls to helper55086c(scalar/vector),5508ec(element/row),
  550980(matrix element); all 321 record IDs recovered,314 complete codes locally
  resolved,7 runtime counts. JSON compact
  metadata is embedded as native_reads.json; tool can regenerate full evidence.

## Real cable session completed; continue offline

AEB closed normally, cable disconnected, COM1 registry/symlink restored to
absent (session restore exit0). Do not relaunch or request the cable again for
work that can be done offline. Original capture/config and derived results:
`go/captures/2026-11-08-prado/` (ignored). `session.json` records restoration.

- Native serial traffic, NOT all USB bus traffic; 9600 baud, buffered echo.
- `serial.71324.jsonl`: 2165 checksum-valid exchanges,0 rejected.
- `verified-transactions.jsonl` includes negative replies. Earlier ad-hoc
  `transactions.jsonl` contains successful replies only; prefer verified file.
- `engine-off-decoded.jsonl`:latest26 fresh packet groups, with raw calibration
  context and corrected display groups. `engine-off-decoded.html`:latest report
  including thermal/battery charts and contextual conversion/extrapolation flags.
  Older engine-off-v2/context/calibrated files are intermediate artifacts.
- Engine never started; pulse widths/RPM zero. No running fuel comparison yet.
- ID `0038340b`, firmware11.52, LPG. Version-query `ca0110db`: exact legacy
  fallback to protocol0 is implemented and tested. This was a real bug fixed.
- Scalar121 returned `000a` =>2560. Main1 length30. Cylinder4/5 length16:
  A/B/C,E/F/G present; D/H=ffff unavailable; I/L not sent. Decoder handles all.
- User saved `PRADO 07 4LTR.ml8`; decoded successfully to
  `config-decoded.txt`: model `MODELLO_2568D`,34 sections2364 settings.
  Optional metadata has defaults; do not infer displacement/cylinder wiring.
- `config` CLI accepts encrypted files with original Resources.dll (read as
  data only), or plaintext INI. Optional --decoded creates a new file.
- Model-specific `read-profile`/`dump` repeats251 distinct successful reads,
  guarded by exact identification and protocol. Regression test compares full
  emitted request-stream digest to captured reads, excluding writes/unsupported.
- Fuel-mode decoder follows native fuel image bit priority80/10/08. Report has
  mode filtering, avoids joining across excluded samples, handles empty mode.
- Go tests, vet, no-cgo tests, nine native PTY cases pass (versions1/2 plus
  captured version0 fallback with --read-calibration, all three echo modes). Report JS syntax and
  functional mock-DOM smoke pass. Browser visual preview still blocked.
- The independent Go client has NOT transmitted to the real ECU.

## Research artifacts (outside repo)

- /tmp/aeb-protocol.asm (full DLL disassembly)
- /tmp/aeb-exe.asm (full EXE disassembly)
- /tmp/aeb-exe-pe.txt (PE metadata and named exports)
- /tmp/aeb-forms.json (full form parse; older copy includes a false empty form)
- /tmp/aeb-native-reads.json (full 321-call inventory with instruction setup)
- /tmp/aeb-showasm.py: python3 ... [dll] START_HEX END_HEX prints compact asm.
- /tmp/aeb binary; /tmp/aeb-synthetic.jsonl, /tmp/aeb-synthetic-report.html.
  These report inputs are explicitly synthetic, never a real vehicle capture.

EXE: ~/Library/Application Support/AEB2001N/wineprefix/drive_c/AEB2001N/__out_release_S.exe
DLL: same directory/ProtoAeb.dll. Hashes, VMT and detailed evidence in docs/protocol.md.

## Remaining meaningful work

1. Finish auditing indirect native read paths; direct helper IDs all recovered,
   seven array counts runtime-dependent (does not affect wire requests).
2. Remaining diagnostic/status bits and indirect read paths. Temperature, MAP
   and default battery conversion now implemented from context. Custom battery
   scaling for other capability profiles is explicitly unresolved, never guessed.
3. Direct Go-client hardware comparison and running petrol/gas data, plus
   physical harness-to-cylinder mapping. Official-app traffic is validated,
   but do not present replay/PTY tests as direct-client hardware validation.
4. Browser visual verification of report is pending: CUA rejected file:// URLs
   under URL policy and explicitly prohibited workarounds. CUA part was closed
   with completion_summary. HTML/template tests and JS syntax checks pass; do
   not route around that browser rejection via localhost/another browser.

## Useful next native leads

All addresses are preferred VAs, image base400000.
- Code table globals C2FCCC..C300CC initialize to identity0..255 at432874.
- Main callbacks54ea9c..54ed50; battery54f9d0; MAP54ec88.
- Timing getter507108 -> object+2358; scalar121 load50d56f.
- Config sensor type object+20e8: scalar134 load50d608.
  low5bits reducer type; bits5..7 gas type.
- Custom gas curve: record138 signed byte vector5 -> object2220, load50dbe3;
  record139 byte vector30 -> object2234, load50e0b7.
  getter503774 indexes params:2 step,3 base temperature,4 point count.
  getter5037e0 indexes ADC table. Setup504740; interpolation4f61f8.
- Gas curve custom support: feature index10 via4ffd10 jump table4ffd20 ->
  4ffec2 tests bit2 of object2360. Capability record3 word vector2 loads
  object235c(first word stored as int32),2360(second word stored as int32)
  at50ca61. Need distinguish raw word array from native int32 destination.
- Reducer sensor setup504030 jump table: index0..31 low5 sensor code.
  Some fixed curves use static float resistance arrays at B8EC0C, B8EE84,
  B8F098 etc plus 4700/pullup resistors, rounded ADC values. Defaults vary
  with model/global app flags; do not blindly pick one table for all vehicles.
- MAP profile record120 signed word vector6 -> object1e6c at52cc4a;
  getter503844(index) returns these parameters. Feature index12 ->4ffe46
  tests bit3 of object235c. MAP callback54ec88 chooses fixed or configured
  gain/offset based on this feature, not just sensor raw byte.
- Battery54f9d0: raw/255*5*multiplier; default multiplier3, some ECU types4;
  alternative takes INTEGER quotient from object170/object174 TAebNumbers.
  Gate507c90 requires object2440 !=0 and bit0 of23f8. Need map these fields
  and ECU type byte20d5 from identification before assigning volts.

## Configuration format evidence

Native4ff7a0: key[i%len] shifted i%5, XOR ciphertext; Prt0 enters feedback
previousPlain XOR decrementing byte counter. Feedback CRLF consumes two normal
lookahead bytes without output. Resources.dll `_GetPass` (NOT `_GetKeyPass`)
is the export bound to b5d26c at4336f1 (stringbaseB5D478+140). Constructor4f6bbe
sets it via4ff4b0. Resources_InitPers4016c8 uses cumulative-byte decode401614
from50717e to50731b. Only this file-format key is needed; do not dump unrelated
password exports. Config decoder checks exact Resources.dll SHA first.

Model-specific config values match capture: Flag1=9344 (2480),Flag2=137 (89),
record3 `80248900`; sensor134=00; vector138 `125c05ec1e`, vector139
`e7e0d8cec3b7aa9c8e807265594e443b332c26211d191613100e0c0b0a08`;
MAP vector120 `6400f4016400f40123003a03` =>100,500,100,500,35,826.
MAP callback54ec88 constants verified1000,1020,10,100. Battery default multiplier
3 except ECU type5d/5e/63 gets4; custom ADC factor gate still needs resolving.

## Native sensor differential verification (latest turn)

Previous goal turn classified as progress. This turn adds authoritative native
function evidence and working context-aware monitoring/report conversions.

- research/extract_sensor_curves.py regenerates derived ADC tables from exact
  EXE hash. Native ad711c is truncation toward zero (x87 RC11), NOT rounding.
- research/nativecheck is a separate 32-bit Windows Go module. It manually maps
  and relocates the hash-checked EXE; never invokes entrypoint, imports, AEB UI
  or serial. Only original interpolation/cast and battery/MAP callbacks execute.
- Original reference: /tmp/aeb-native-sensors-v4.json, checked-in factual output
  internal/telemetry/testdata/native_sensors.json. 7168 comparisons:5120 exact
  temperature integer results +2048 float battery/MAP results (tol1e-12).
- Native comparison caught float64 cancellation at exact degree boundaries;
  integer-rational interpolation now matches ALL original results.
- Context records3,120,134,138,139,194 retained with raw bytes/timestamps; importer
  resets context on changed identification or serial. Reports recompute context
  derived values, tested against deliberately stale cached values.
- monitor --read-calibration guards exact identification0038340b, reads3,120,
  134,194 and custom138/139 iffFlag2 bit2. Existing defaultmonitor stays compatible.
- This ECU sensor134=0 ->both default48point tables, base-55 step5,4700/4700.
  Reducer code0 branch5040ab GetPersCode2000 unsupported=>empty=>false.
  Gas default branch code1000 Resources507242 empty=>false, SubCliCode=0,
  sensor134 available so legacy branding override not taken. Type0x38 only is
  supported for automatic temperature selection; other types explicitly noted.
- Record194byte12 ->object23f8 due int32 expansion of bytevector at23c8.
  Bit0 clear means defaultbattery scaling irrespectivehostenable2440. IDbyte1
  is nativeobject20d5 (GetIdentification destination20d4 at4fd667).
  Defaultfactor3 except5d/5e/63 use4, validatedoriginalcallbacks allADC.
- Actual engine-off temps raw0 =>app extrapolation177C, outsideADC2..252. JSON
  retains/flags them; physicaltemperaturechart omits. They are not established
  sensor measurements. BatteryADC0 =>0Vappvalue; modeinactive; MAPraw86=>.943137bar.
- New chart labels G1A..G1E/G2A..G2E use app display groups, not physical banks.
  DFM LabelE captionA/top185; I captionE/top155; L captionE/top265. Petrol form
  matchingLabelInj controls confirms. Earlier docs calling A-I,L harness letters
  were corrected; originalJSONchannel IDs retained for compatibility.

Next useful offline research: diagnosis flags/error IDs and packet8; FormDiagnosi
Timer interval3000ms/TimerTempi50ms. Only _FormDiagnosi global exported in PE
list, so recover TimerTimer event address from class method table or trace VMT.
Potential cylinder-count setting: saved Accensione-Cambio.NumeroCilindri=193 is
encoded, not literal cylinder count. It is dynamically created, absent in the
173 form catalogue. Do not infer engine count from default metadata N cilindri=0.

## GasScope GUI milestone — 2026-11-09

- Implemented embedded Svelte 5/Tailwind 4 UI with uPlot, a loopback Go server,
  and a native system webview. macOS app built at `bin/GasScope.app`; browser
  mode uses the same embedded assets. See `docs/gui.md` for builds and usage.
- Separate six-channel petrol/gas charts, channel toggles, pause/resume,
  selectable time windows, RPM/pressure/fuel/spread, recording, raw JSONL/CSV
  exports and validated recording replay. Simulated data remains labelled on
  export/reopen. Gas-off periods and absent readings stay gaps.
- Read-only acquisition integrates identification, legacy fallback, timebase,
  supported calibration and packets 1/4/5. Serial discovery now works across
  platforms; macOS excludes unrelated Bluetooth/audio ports.
- Native macOS visual passes verified empty/live/stopped states, toggles,
  pause/resume, history selection, save and normal window fit. Browser passes
  verified compact layout and file import. Hover values were visible in the
  native chart. Drag selection is implemented but native automated pointer
  tests did not reliably trigger it; it is not counted as visually validated.
- Stress pass seeded 30 minutes, then continued capture beyond 10,000 samples.
  Shallow sample reactivity, visible-window plotting, stable metadata and 1 Hz
  overview painting keep the retained 9,000-point history responsive. Latest
  30-minute view observation: renderer ~5% CPU/~171 MiB RSS on this Mac.
- Go tests/vet, GUI race tests, no-cgo tests and frontend checks/tests passed.
  Windows/Linux no-cgo backend cross-builds passed. Native Windows/Linux runtime
  validation is outstanding. PTY integration covers real native serial I/O,
  SSE, six-channel scaling, checksum failure, port restoration and replay.
- Saved native demo screenshot: `docs/gui-demo.png`. Test sessions stayed local;
  the long-running native demo and temporary preview server were stopped.

The GUI milestone is ready for car testing. The larger research goal remains
active: direct Go-to-ECU serial validation, running petrol/gas comparison against
AEB, physical wiring mapping and remaining diagnosis decoding are outstanding.
