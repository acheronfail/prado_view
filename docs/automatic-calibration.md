# Automatic calibration investigation

The installed AEB binary contains two separate workflows: the legacy
`FormVisualizza` calibration routine and the newer `AutoCalUI` acquisition and
automatch workspace. Prado View now exposes basic calibration in Configuration →
Calibrate, using the exclusive acquisition owner. A saved
AutoCal section alone does not establish that the connected ECU supports the
newer workflow.

## Reproducible legacy evidence

[autocal_runtime_evidence.py](../research/autocal_runtime_evidence.py) isolates
bounded native handler slices in the hash-checked EXE and protocol DLL. Every
call is intercepted; no entrypoint, UI, OS, wait, reconnection or serial code is
allowed to execute. Results are retained in
[autocal_runtime_evidence.json](../research/autocal_runtime_evidence.json).

```sh
/path/to/research-venv/bin/python research/autocal_runtime_evidence.py \
  /path/to/__out_release_S.exe --dll /path/to/ProtoAeb.dll \
  --output /tmp/autocal-runtime.json
```

The harness verifies six control cases, two completion cases, eight capability
predicate cases, five nested reconnect/readiness cases, three internal-flag
resets, twelve normal progress stages, four serializer inputs and256 generic
fault-mask cases. The native language-assignment slice is independently executed
with integer tokens replacing allocated strings, then all generic error-mask
branches are executed against those bindings.
EXE addresses and code-range hashes are included in the
artifact. The DLL class VMT at `0x7e2e40`, slot `0x90`, selects `0x418368`;
its serializer slice is independently executed with synthetic buffers.

| Legacy action | Body before checksum | Complete request |
| --- | --- | --- |
| Start | `00 13` | `00 13 13` |
| Poll | `00 14` | `00 14 14` |
| Stop | `00 15` | `00 15 15` |
| Finalise | `01 12 00` | `01 12 00 13` |

These requests are established by isolated native serialization, not an actual
calibration capture. They must not be confused with scalar writes whose first
byte can also be `13`. The stack length pointer is an IN/OUT payload length;
the other stack argument is the receive-buffer capacity. Start/stop have zero
outgoing bytes and capacity two; poll has zero outgoing bytes and capacity five.
The ASCII `3030` / `3030303030` initial buffer contents are therefore not sent.
Receive capacity does not establish the ECU's actual reply length or semantics.

`ButtonAvviaClick` (`0x4e2440`) selects the basic handler or advanced branch
using its checkbox. In the basic handler, native local states zero and two
attempt start; accepted start changes state to one. A failed start retains the
previous state. State one attempts stop, then invokes a three-second wait,
the reconnect helper with argument20000, and an internal-flag reset, returning
to local state zero. The native stop path does this even when the intercepted
transport reports failure; that is evidence of AEB behaviour, not a reason to
claim successful cancellation in PradoView.

The poll parser at `0x4dfa14` first checks response byte1 for an error. For the
normal path it treats byte0 as signed, dispatches stages0 through12, and normally
computes progress as integer `stage * 100 / 13`. Stage12 has a separate completion
branch:95%, finalisation with one zero byte, reconnect and configuration work, then100%.
Thus neither reaching a high percentage nor a successful start ACK proves that
calibration has completed or its settings have been saved.

The complete outer completion branch is now executed in isolation, intercepting
all nested helpers. It invokes finalise, waits3000ms, calls reconnect with20000,
clears an internal flag, invokes configuration helper mode2, shows100%, waits1000ms and sets
local state two. It reaches100% even when the finalise transport call reports
failure. These are native UI transitions, not a successful-write guarantee.
The configuration helper's effects still need to be verified in this workflow.

The nested reconnect helpers (`0x50b7e8` / `0x50b8d0`) are now independently
executed with synthetic time and intercepted I/O. The first invokes protocol
slot8c, temporarily pauses an enabled timer, waits800ms and attempts connection.
It retries failed connection attempts every500ms within its caller-supplied
20000ms window, then invokes a separate readiness loop with30000ms timeout.
That loop requires the native read value172 (`ac`), polling every500ms.
Immediate success, delayed connection, delayed readiness, connection timeout
and readiness timeout are covered; the original timer state is restored.
Connection and readiness failure both return false. The outer completion branch
ignores this return value too, reinforcing why Prado View must verify success.

An earlier interpretation of `0x4fc004` as a configuration refresh was incorrect:
the whole routine only writes zero to object byte `0x37e0`. Three isolated
inputs verify that reset. It does not read any settings. The subsequent mode2
configuration helper is a separate operation; the flag reset must never be
treated as evidence of configuration readback.

Two capability predicates (`0x507abc` and `0x507b04`) are independently verified
across available/unavailable and bit-set/clear inputs. Both require the native
capability-availability flag; their masks are8 and64 in the word at object
offset `0x23ec`. This establishes those predicates, not the entire UI routing
or a supported calibration mode for the fitted ECU.

## Go status model

[internal/autocalibration/status.go](../internal/autocalibration/status.go)
decodes a complete five-byte legacy poll buffer without ECU I/O. Tests compare
normal progress and the stage12 boundary with the native artifact. All nonzero
fault bytes take priority over any stage, including12; fault/detail bytes and
all raw bytes are retained. Unknown fault-free stages and incomplete buffers are
rejected. No missing bytes are fabricated from the native initial buffer.

`NeedsFinalising` reports95%, never verified completion. The acquisition owner performs the established completion lifecycle and full
readback before reporting success. The native generic fault bindings are now recovered. `Status.Problems()` returns
all conditions in AEB's display order, separately from stored diagnostic trouble
codes. The Calibrate panel uses these messages without exposing raw protocol controls.

| Status byte1 mask | Recovered condition | Native language index |
| --- | --- | --- |
| `04` | Ignition signal missing |407 |
| `08` | RPM signal missing |408 |
| `02` | Reducer/water temperature too low |409 |
| `01` | Gas temperature too low |410 |
| `10` | ECU reset instruction |411 |
| `20` | ECU configured for monofuel |469 |
| `40` | Check MAP sensor |470 |

These are calibration conditions reported by AEB, not independently confirmed
vehicle faults. Displaying one does not clear diagnostics, reset the ECU or
retry calibration. The Go messages use clear wording while the artifact retains
AEB's original English labels and keys.

Bit`80` enters a separately product-gated path. The gate is now established:
initializer432607..43263a obtains personalization selector`0x20000`, saves its
string at`c30528`, and getter432e78 supplies it to the fault branch4e09ee..4e0b34.
The hash-checked Resources.dll factory decoder reports this selector **false**
for the installed product. This is product personalization, not ECU capability.

When enabled in synthetic inputs, detail byte2 bit`01` selects nozzle-too-small
(language902); only if that bit is clear can bit`02` select nozzle-too-large
(903). Both bits set therefore select902, not both messages. With the gate false,
bit80 absent, or neither detail bit set, this branch adds no nozzle message.
Prado View retains the unclassified numeric fault and complete detail byte on the
verified installed profile; an ECU detail bit alone must not imply a nozzle
diagnosis or a different product profile.

`research/autocal_nozzle_evidence.py` independently executes the restricted pure
Resources.dll decoder, verifies the initializer/getter bindings and executes the
bounded native fault branch for1,024 cases: both gate states, bit80 present/absent
and every detail byte. String allocation, product predicate and message building
are intercepted; actual GUI, imports, OS, serial and entrypoints do not execute.
The compact artifact is `autocal_nozzle_evidence.json`. It supersedes the old
product-routing unknown in `autocal_runtime_evidence.json`, without changing that
historical artifact. Go tests compare the routing/priority and verify every
installed-profile detail remains faulted and numeric, with raw bytes preserved.
No car fault is induced and no nozzle/tuning recommendation is inferred.

Go tests compare every one of the256 native generic error combinations, keeping
all simultaneous conditions and their native display order. Stage12 with an error
remains faulted and cannot trigger finalisation.

## Internal Go protocol calls

[internal/protocol/autocalibration.go](../internal/protocol/autocalibration.go)
now implements the four independently recovered wire operations for protocol0.
These internal methods are called by the acquisition owner; the GUI exposes
the guarded workflow rather than arbitrary protocol operations.
Start/stop/finalise preserve the raw transport reply without assigning meanings
to its bytes; replies exceeding native capacity are rejected. Poll requires a
complete five-byte buffer. No operation retries on failure. Calibration finalise
does not add the separate disconnect used by complete configuration restore.

Tests compare the emitted frames against the native serializer artifact over
fragmented transports with no echo, byte echo and frame echo. They cover reply
bounds, short polls, unsupported protocols without I/O, negative status and
checksum failures. This is offline protocol evidence, not vehicle validation or
proof that a start reply means the ECU accepted calibration.

## Acquisition owner

`Session.RunBasicCalibration` now implements the internal basic-calibration
workflow. The GUI starts an owned background job and provides an independent
Stop request. Before the first command it requires the
supported exclusive session, a matching fresh complete baseline, a nonempty
saved-backup result, repeated baseline/access/override checks, and unchanged ECU
identity and serial number. The runtime-mode guard validates the native ten-byte vector217 when available
and rejects active advanced calibration (byte0/mask1). On the captured legacy
0038340b profile, an exact unavailable reply (status202, payload10) instead
requires a fresh, complete thirty-byte194 reply with byte9/mask8 clear. This
check runs both before and after the backup. Malformed successful replies, other
negative replies and transport errors cannot use this fallback. Negative replies
are retained separately in the action audit; no successful217 data is invented.

The owner polls at250ms, reports the observed status without exposing its mutable
control state to callbacks, and limits operation to ten minutes /2400 polls.
Cancellation before finalisation takes the stop path. Once finalisation starts,
verification completes independently of UI-request cancellation. Fault responses
follow the native exit path without an extra reset, stop or finalise command.
Unknown but aligned stages take the stop path. An uncertain transport exchange
ends the session without sending another calibration command or retrying it.

Stop/finalise success is followed by the native three-second delay, disconnect,
800ms delay, reconnect and bounded readiness polling. Identity and serial must
match. Two complete readbacks must agree in both assembled file values and every
raw read/availability result before the owner reports verified completion. It
refreshes the engineering context and invalidates cached diagnosis afterwards.
Cancellation has its own outcome and does not claim to restore the old map.
No blind rollback is performed; the original complete backup is retained.

Recording actions retain command attempts/replies, raw poll buffers, the backup
reference and final readback SHA256. The recording parser rejects a claimed
verified outcome without acknowledged start/finalise, a fault-free terminal
stage, reconnection and a readback digest. Cancellation requires the acknowledged
stop path and verified readback instead. Calibration conditions remain separate
from stored diagnostic trouble codes.

Simulated ECU tests cover backup failures, empty backups, stale settings,
advanced mode, malformed mode/status, overrides, identity/serial changes before
start and after finalise, cancellation at ordinary/terminal stages, unknown
stages, faults, lost start/poll/stop/finalise replies, readiness timeout, unstable
readback, cancellation during finalisation, the operating limit and callback
isolation. Recording tests reject incomplete or contradictory success evidence.
These results establish the offline owner behaviour, not physical calibration.

## Configuration UI and saved results

Configuration → Calibrate provides Start calibration, observed progress and Stop.
Start requires a fresh session-bound ECU snapshot; staged drafts/files cannot be
used as live baselines. Preparation asks for a warm engine on petrol. Native
stage2 uses the recovered calibration RPM (scalar150) for its hold/idle instruction
when that setting is available; other phases use short, dedicated status labels.

All ECU requests remain on the acquisition owner. Other ECU controls are disabled
and server-side requests are rejected while calibration owns the session. Stop
only cancels the work context: the job stays active until its established stop,
reconnect and readback path has actually returned. Once finalisation starts, the
button changes to Finishing. HTTP-request completion does not end the job.

The GUI durably saves the original complete backup and prepared audit before
allowing the start command. Successful or cancelled runs with a complete readback
also save an after file. Before/After links download the corresponding AEB `.ml8`
files; normal file opening/comparison can inspect them later. Cancellation does
not imply that the after file matches the original backup. The configuration
workspace refreshes from the saved, verified result automatically.

The UI caps progress below100 while saving results and syncing the final audit.
The final audit must sync before its completion action is published. A sync
failure remains a storage failure even when the technician also pressed Stop;
it cannot appear as a successful completion or an ordinary cancellation.
Verified recordings include a completion timestamp; charts place the calibration
marker at that time, not at the original Start click. Cancelled, failed and
unverified runs do not produce a completion marker.

The demo follows the same UI/storage flow with explicitly simulated actions.
HTTP tests cover completion, before/after file downloads, stale sessions, unknown
request fields, overlapping runs, locked controls, cancellation, backup storage
failure and immediate cancellation. Race-detector checks pass. Browser review
verified preparation, progress, completion and cancellation with result links;
no serial adapter was opened during these checks.

During calibration collection, the same owner reads live packets1/4/5 before
each status poll using the established `Session.Next` decoder and diagnosis
cadence. Both bank timings, RPM and sensor data continue to reach the live charts.
The ordinary recording writer also receives these complete raw snapshots when
recording is enabled; live-only use still creates no telemetry recording.

The Live view retains a compact calibration status and Stop control beside the
charts. It uses the same backed-up RPM target and phase instructions as the
configuration panel. That panel additionally shows the observed live RPM during
collection. Backup, disconnect/reconnect and final complete readback can still
produce sampling gaps; those gaps are retained rather than interpolated.

Frequent RPM/progress updates use a compact session-bound SSE event, avoiding
retransmission of the entire action history per sample. Telemetry failures end
serial use without another calibration command. A sample-storage failure cancels
through the aligned stop path, preserves the persistence error even if saving the
after file succeeds, and prevents a successful UI outcome.

Tests verify packet ordering and timing scale, failures at each live packet,
cancellation between packets, live counts and recorded raw snapshots during
calibration, live-only recording semantics and storage failures before finalise.

## Legacy advanced routing and command evidence

`research/autocal_advanced_routing_evidence.py` executes three bounded native
paths with synthetic objects and every UI/import/OS/transport boundary intercepted.
The retained compact artifact is `autocal_advanced_routing_evidence.json`.
It establishes routing and native calls, not a complete supported ECU workflow.

ButtonAvviaClick4e2440 dispatches only when local form-kind65c equals1. It reads
CheckCalibrazioneAutomaticaAv at field570: unchecked calls basic4e2470; checked
calls advanced4e26b0. All six combinations of kinds0/1/2 and checkbox states are
executed. The previously recovered FormShow branch4dd8c4..4dd99b derives that
checkbox from runtime217/index0 bit0 and disables the checkbox while that bit is
set. This choice is separate from the newer component-based workflow below.

The advanced handler checks transport-vtable predicateE4 before taking action.
It obtains runtime217/index0 through the native indexed engineering getter. The
576 executed cases cover three form kinds, predicate true/false, capability
available/unavailable with bit8 clear/set, local start-status bit0x10 clear/set,
helper success/failure and mode values0/1/2/3/254/255. Observed branches are:

| Runtime bit0 | Additional condition | Native action |
| --- | --- | --- |
| Clear | Local form status5f0/mask0x10 clear | Set bit0 through217/index0, retaining every other bit |
| Clear | Local status mask0x10 set | Show an error; no write |
| Set | Capability predicate507abc false | Clear bit0 through217/index0, retaining every other bit |
| Set | Predicate507abc true | Call54e3e4; no direct217 clear in this branch |

Predicate507abc requires both its availability byte2440 and bit8 in the word at
23ec. The exact fitted-ECU capability routing still needs actual read evidence.
The local status bit is retained as an unclassified native start gate; it is not
translated into an invented engine-stop requirement. The native setter's primary
write descriptor is unsigned byte217/index0. Sibling runtime cache values remain
untouched. A cached active bit describes the native mode; it does not establish
that the ECU is currently collecting useful data.

Helpers54e3e4/54e3f0/54e3fc call54e408 with subcommands1/2/3 respectively. With its
transport predicate true, the helper calls protocol slot90 with operation24 hex,
one outgoing subcommand byte, and receive capacity1. The native return is true
only when the reported reply length is nonzero and its first byte is1. It does
**not** check the transport function's Boolean return. The6,144 executed cases
cover each subcommand, both predicate/transport results, lengths0/1 and all256
reply-byte values. Thus a synthetic transport failure plus length1/byte1 still
returns true in AEB. This must not be adopted as verified Prado View success.
These are EXE-level transport arguments; this artifact does not independently
execute DLL serialization or prove actual ECU reply shapes. That routing artifact establishes subcommand1's call site in the advanced
active-mode branch. The follow-up lifecycle artifact below binds all three
subcommands to their named native controls rather than inferring their meanings
from numeric order.

Prado View's I/O-free `DecodeRuntimeMode` requires the complete ten-byte vector,
retains every raw byte and classifies only byte0/bit0. The basic acquisition
preflight uses that model, records the complete reply and rejects active advanced
mode before starting basic calibration. Tests compare every native handler case,
sweep all256 flag-byte values, reject malformed payloads and verify copied raw
buffers. Owner tests confirm opaque flags survive preflight and that even values
remain eligible while odd values block without any write or calibration command.
The decoder does not authorize advanced control writes or infer capability.

Advanced Start/Stop remains unexposed while its collection, persistence,
cancellation, error and post-command readback lifecycle are unresolved. A complete
configuration backup must not be assumed to preserve all runtime217 state. For an ECU that actually supports these records, further work must establish
command effects and collection completion/cancellation, including preservation
and readback of233, before selecting an owner sequence. The fitted ECU already
reports217 and233 unavailable, as documented below.

## Advanced Reset, Restart and Force finish

The follow-up `research/autocal_advanced_lifecycle_evidence.py` binds the named
configuration callbacks and independently executes the DLL serializer. The
installed form's ButtonAdAutocalReset/Restart/End call the following helpers:

| AEB control | Native callback | Subcommand | Complete legacy request |
| --- | --- | --- | --- |
| Reset |47fb9c |1 |`01 24 01 26` |
| Restart |47f958 |2 |`01 24 02 27` |
| Force finish (Forza fine) |47fa6c |3 |`01 24 03 28` |

The artifact retains six complete callback cases (helper true/false), six
independent refresh traces and three isolated native DLL serializer cases.
ProtoAeb.dll VMT slot90 selects418368; its bounded4183c8..41844d serializer emits
one outgoing byte, operation24 and the subcommand. Reply capacity is1. These are
native bytes established without a car, not captured firmware acceptance.

Each callback calls54e120 only when the command helper reports true, then shows
a message. Reset also refreshes the graph; Restart invokes a UI control refresh.
Force finish updates tagged UI controls10 and3 with Boolean values0 and1
through common control helpers; their visual effects are outside this trace. These are UI operations, not a demonstrated save/restart or a
verified configuration outcome. There is no basic-operation12 finalise or full
configuration readback in these bounded callbacks. The separate legacy advanced
button's active/capability8 branch invokes the same Reset helper, so it must not
be silently renamed a harmless pause or a verified cancellation.

**54e120 is not read-only.** It waits500ms, invokes12 row-helper reads for203 and
12 for216, clears local cache markers, and calls502340. With its transport
predicate true,502340 invokes18 row-helper reads for204 and then18 for205, unless
its status flags outside mask4 abort that nested helper. It then invokes12
row-helper calls for234 and vector helpers for217/218. Finally it calls the
**write** helper550a9c for233 with descriptor`0xa1e9`: ten unsigned cached values
from27d0. The harness seeds those values and verifies the emitted write binding.
Read helper payloads/status are simulated, so the traces do not establish actual
successful reads, their wire shapes or resulting cache/map values. Descriptors,
indices and destinations are retained exactly rather than inferring map cell
meanings from their layout.

The caller continues toward233 even after the nested204/205 reader aborts. The
routine has no complete verification result. Calling it as a generic refresh
would therefore introduce a state write and potentially use stale map data. The follow-up parameter artifact below establishes the233 defaults, six region
requirements and core file exclusion. The remaining four bytes, ECU persistence,
the runtime state affected by Reset/Restart/Force finish and the automatic
collection loop still require investigation. Neither
a complete file backup nor a message box proves those runtime states are saved
or restored.

Prado View now contains internal protocol primitives for all three requests, with
legacy-version gating, transport/checksum/status validation, exact one-byte reply
shape and no retry or implicit refresh. They return the raw byte, including0 and
unknown values; the caller must not treat a nil error as successful calibration
or persistence. They do not reproduce AEB's ignored transport return. No CLI,
GUI or acquisition-owner path exposes these advanced primitives yet. A complete
advanced owner must preserve the relevant runtime state, distinguish reset from
finish/cancel, establish the233 dependency and verify the actual outcome before
these controls can be offered to a technician.

Protocol tests compare all three native frames with fragmented no/byte/frame
echo, preserve all256 reply values for each action, reject malformed lengths,
negative statuses, checksums and truncated exchanges without retries, and reject
unsupported protocol versions before I/O. Physical command/reply behaviour and
advanced persistence remain unverified. No vehicle operation is performed by the
research harness or tests.

## Record233 parameters and core file persistence

`research/autocal_parameters_evidence.py` now executes the bounded233 core
section5483a9..54869e in modes0/1/2/4/8/64/128, with the section mask clear/set and
simulated transport statuses0/4:28 cases. Only the read, write and callback
boundaries are permitted; any INI getter/writer call would fail the harness.
It separately executes the native six-field display bindings through50905c and
native integer conversion for256 varied vectors, retaining1,536 displayed values.
The compact artifact is `autocal_parameters_evidence.json`.

The ten-byte block has six native region acquisition requirements:

| Index | AEB region | Native initialized value |
| --- | --- | --- |
|0 |LL |8 |
|1 |LH |5 |
|2 |ML |5 |
|3 |MH |3 |
|4 |HL |3 |
|5 |HH |2 |
|6..9 |Not assigned a meaning |0 |

Display47c4da..47c5be binds these indices to EditLL/LH/ML/MH/HL/HH. Their widgets
use whole values1..15 and EditStandardAKeyPress. Native getter233/index preserves
the unsigned value directly. The abbreviations are retained without inventing a
physical bank/cylinder or RPM/load-axis mapping. Existing out-of-range/custom
bytes remain actual data; widget bounds do not authorize read-time normalization.

Mode1 (core file load) and64 (initialization) install the ten defaults, including
zero tail bytes. Mode4 (core file save) neither serializes nor transports233.
Mode2 reads the complete233 block; an unavailable response leaves cached values
unchanged in the native code. Mode8 writes the complete cached block. Mode128
publishes a callback descriptor. This explains why a displayed default is not
evidence of ECU support and why the established core `.ml8` bindings do not
preserve this state. It does not prove ECU nonvolatile persistence or every
possible component callback in other products.

The previous refresh54e120 writes the cached233 block following its map reads.
An advanced owner must capture an actual fresh233 reply separately, retain all
ten bytes alongside the ordinary file backup, establish what Reset/Restart/Force
finish change, and verify the post-command state. Restoring an ordinary file
alone must not claim to restore these runtime parameters. Missing233 must not be
replaced with the initialized defaults.

Prado View now provides an internal exact-length legacy `ReadAdvancedCalibrationParameters`
primitive that reads233 only, validates transport/status and retains all ten
bytes without a refresh, retry or state write. The I/O-free `DecodeAdvancedParameters`
model copies the raw block and projects the six region requirements, preserving
the opaque tail and all custom values. Tests compare every native display value,
check file/default evidence, reject malformed lengths and mutable-buffer aliasing,
and cover fragmented echo variants, unavailable replies and unverified versions
without additional I/O. These APIs are internal building blocks; the GUI still
requires the complete advanced owner lifecycle and fitted-ECU validation.

## Newer workflow distinction

The DFM declarations associate `AutoCalDM.AUTO_CAL_ENABLE` with serial code330,
`MODULE_VERSION` with371, and `NUM_ATUOMATCH_EXECUTED` with372.
`ActionFinishAutocalExecute` (`0x41d77c`) copies the `MaxAutomatch` component
(357/row2) to the executed-count component before its completion helper.
It is a different path from legacy operation12. The previously recovered
[default-value evidence](../research/autocal_defaults_evidence.json) establishes
engineering defaults only, not permission to start that acquisition workflow.

## Fitted ECU eligibility and retained capture

The existing November8 vehicle capture contains a successful thirty-byte194
reply and canonical unavailable replies for both217 and233. A minimal fixture
in `internal/autocalibration/testdata/fitted-capabilities.json` retains only
these three checksum-validated transactions, identification0038340b and protocol0;
it contains no ECU serial or vehicle settings. The later aggregate capture
contains these same transactions and is not an independent observation.

`research/autocal_eligibility_evidence.py` executes native helper54e274 across36
connected/model/status/stale-cache combinations. With an unavailable-record
status, native advanced eligibility is false regardless of the stale217 cache.
Its disconnected special-model fallback and permissive handling of other error
flags are not implemented in PradoView. A further512 cases establish predicate
507abc: record194 byte9/mask8 selects the active advanced Reset-style branch.
That bit alone does not establish general advanced support. It is clear in the
captured reply; the unavailable217/233 replies establish the fitted profile's
lack of those advanced records.

Basic calibration now accepts that exact supported unavailable-mode path only
with fresh corroborating194 data. Owner tests cover the captured profile,
backup ordering, both preflights, capability changes during backup and malformed,
conflicting or unsupported replies. Recording validation retains the negative
mode probe and requires fresh valid capability evidence for prepared or attempted
operations. This establishes preflight compatibility, not physical acceptance of
Start, Stop or Finalise.

## Work still required

- Fitted-ECU capability reads are established from retained physical traffic.
  Advanced collection/completion/cancellation remains separate work for a profile
  that supports its records; do not infer support from file sections or receive capacity.
- Recover exact successful and failed reply shapes and the remaining poll fields.
  Product-specific bit80 routing for the installed release is now established.
  Recover native connection-loss/cancellation cleanup; the implemented owner
  already has its separately tested stop and uncertain-transport behavior.
- Trace the configuration mode2 helper and dependent state changes, including
  any differences between ordinary and advanced calibration. The outer branch
  is recovered, including its ignored finalise error.
- Validate the basic workflow on the fitted ECU, including the unavailable-mode
  preflight path, actual command reply payloads, stable saved results and restoration from
  the original backup if required. Advanced acquisition remains separate work.
- The implemented basic workflow already has simulated owner, storage and UI
  coverage and a procedure in the consolidated checklist. Physical validation
  remains pending. Keep advanced acquisition distinct. OBD is outside scope.

The [calibration-settings editor](calibration-settings.md) now exposes the native
ordinary RPM/temperature/default-time and advanced numeric parameters with staged
review and backup/verified restore. This edits settings without starting
calibration. The fitted live safety-time122 is unavailable; nozzle controls remain
separate product research. Physical calibration validation is still outstanding.
