# AEB2001N protocol evidence

These findings combine local static inspection of AEB2001N **8.0.0.33** with
captured official-app sessions and a direct Go read/chart validation on
2026-11-09. The independent client now reads the real ECU successfully;
1019 Go snapshots and exact official numerical-display matches are retained.
See hardware-validation.md. Go maintenance writes remain hardware-unvalidated.

## Source binaries and reproducibility

There is no upstream AEB source in this repository. The EXE and protocol DLL
are native **32-bit x86 C++Builder with Delphi/VCL components**, not C#/.NET.
Both PE CLR directories are absent. Native markers include `fb:C++HOOK`,
`System::UnicodeString` and `Vcl::Forms::TForm`.

| Binary | SHA-256 |
| --- | --- |
| `__out_release_S.exe` | `714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433` |
| `ProtoAeb.dll` | `6bb0792f5b0e97ef6a8ad7dbdaad86b208a59bfa34bcc9234da0b0fe7354f55b` |

Addresses below are **preferred virtual addresses** for these binaries, both
with image base `0x400000`. Subtract that base to get an RVA. They are not file
offsets. The binaries themselves are not checked in.

```sh
objdump -p /path/to/ProtoAeb.dll
objdump -d --x86-asm-syntax=intel /path/to/ProtoAeb.dll
objdump -d --x86-asm-syntax=intel /path/to/__out_release_S.exe
python3 research/extract_dfm.py /path/to/__out_release_S.exe \
  --output /tmp/aeb-forms.json --catalog /tmp/aeb-catalog.json
```

The extractor parses all 33 embedded `TPF0` forms without errors for this EXE (one literal signature is ignored).
The checked-in `internal/telemetry/catalog.json` contains the **173 data
components** declared by those forms, including offsets, serial codes, widths,
signedness, formula coefficients, callbacks and vector/matrix coordinates.
It excludes UI layout and proprietary executable code. This is a catalogue of
form declarations, not a claim to cover every dynamically constructed field
or every ECU/firmware version.

## Core wire format

Requests append the unsigned 8-bit sum of body bytes, modulo 256. The adapter
can echo requests byte-by-byte or as one buffered frame. The DLL implements
both paths. The client validates echoes; `--echo none` is also available for a
transport known to suppress echo.

```text
Identification:        00 02 02
Session start:         01 00 3a 3b
Protocol version:      00 25 25
Disconnect:            00 01 01

Successful response:  53 LENGTH PAYLOAD... SUM
SUM = (53 + LENGTH + every payload byte) modulo 256
```

The response checksum excludes the request and its echo: DLL `0x4176f4`
resets the accumulator after transmitting. `0x41770c` adds the received status
byte and recognizes `0x53` as success. `0x4179e0` compares the checksum byte to
the running sum. `0x416a08` reads words low byte first. Synthetic response
`53 04 01 02 03 04 61` contains payload `01 02 03 04`.

Error statuses include `0x96` and `0xca`, with different bodies. The client
stops and closes the transport on an unexpected status, checksum, echo or
length error. It does not retry on a potentially misaligned stream. The exact
checksum-valid version-query reply `ca 01 10 db` is a supported exception:
like the official app, Connect retains protocol version 0 and continues.

## Read operations and important correction

**Streaming diagnostic packets use command `48`, not `08`.** The initial
client exposed `08` as a generic record read; it is a scalar parameter read.
The diagnostic timer calls vtable slot `0xac`, whose target is `0x4195fc`,
which explicitly emits `48 RECORD CHECKSUM`. The current monitor uses this
packet path. The `read-record` compatibility command remains a scalar read;
use `read-packet` for diagnostic packets.

The protocol class VMT is at DLL `0x7e2e40`, obtained from the class pointer
at `0x7e2de8`. This ties EXE virtual call sites to actual DLL functions:

| Read | Legacy slot / DLL method | Body (before checksum) |
| --- | --- | --- |
| Scalar | `a0` / `418834` | `08 ID` |
| Vector | `a0` / `418834`, array flag | `28 ID` |
| Vector element | `a4` / `418d7c` | `09 ID INDEX` |
| Matrix row | `a4` / `418d7c`, array flag | `29 ID ROW` |
| Matrix element | `a8` / `4192dc` | `0a ID ROW COLUMN` |
| Diagnostic packet | `ac` / `4195fc` | `48 ID` |

Version **2** uses slots `150`, `154`, `158`, with method targets `418aec`,
`419040`, `419480`. Its scalar/vector/element/row/matrix command byte is one
higher, and a separate bank byte follows ID. For example, serial code 300
becomes scalar `09 2c 01`, or vector `29 2c 01`. Packet `48` is unchanged.

For legacy versions, form serial codes >= 255 subtract 255 from the wire ID
and use the DLL's default selector `ff` ahead of ID. For example code 300
becomes scalar `08 ff 2d`. The encoding is established by EXE `0x8c84d4` and
DLL's upper-code-flag branch. This extended branch requires version >= 1.
It is implemented but needs hardware verification, including selector behavior.

Integer widths and signedness affect reply parsing, rather than these request
bytes. Whole vectors return multiple values in the payload. Matrix reads are
performed row-by-row. General parameter support is read-only; arbitrary writes and
firmware/programming paths are not exposed.

## Diagnosis reads (desktop Checks)

The captured profile `0038340b` uses vector29 (`28 1d 45`): five bytes, with
fault index `group*8+bit`. All 74 captured replies are `0000000000`. Native
`5056b4` chooses29 for ordinary types; types14/17/47/48 use57 instead (type
gate initialized at `4fd679..4fd6ee`). The normal constructor `4a599a..4a6173`
loads labels from `LANG_MAIN`, a JSON resource embedded in the EXE. Indexes
233..241,799..806,1024..1026 supply list positions0..19. Position10 is reserved;
unknown bits remain unknown. `research/diagnosis_methods.py` reproduces the
English label indexes and the form's Tag masks as data, without running AEB.

The three-second diagnosis timer is `4a700c`, reaching `4a9404`. Injector fault
details conditionally read scalar32 (gas) and33 (petrol) when aggregate bits0/1
are set (`4a9694`, `4a9b92`). This profile uses byte masks. Type35 additionally
combines34/35 as high bytes and is not enabled by the desktop profile. The native
`4aaf30` compacts masks for textual cylinder lists; our UI retains wire-slot
bits and maps them directly to the established ECU display channel IDs.

Scalar172 (`08 ac b4`) is a uint16 override mask: 61 captured replies are0000.
DFM `ImageOff*` Tags are1,2,4,8,16,32,64,128,256,512 for A..I,L. Off ORs a
Tag; On clears it. These are petrol substitution masks, not physical cylinder
numbers. Desktop reads the mask but does not write it. Each raw parameter and
its timestamp is recorded; replay recomputes diagnosis instead of trusting
cached labels or masks. “Reported” does not distinguish active from historical
faults, prove diagnostic enablement, or certify mechanical injector health.

The Off/On handler capability gate is still material: `507118` returns object
20e0, loaded from scalar21 at `514b08`, **not the serial protocol version**.
Captured21=02. **Correction:** feature27's pointer is at `4ffd20+27*4=4ffd8c`
and targets `4ffe74`, which tests **first capability word bit5** (object235c,
mask20). The captured first word2480 leaves this bit clear, so the ordinary
type38 branch passes the connected/configuration-level gate. An earlier analysis
used the wrong jump-table entry and incorrectly concluded substitution was
unsupported. `diagnosis_methods.py` now reads the pointer and TEST instruction
from PE data directly; `research/injector_control_evidence.json` records the
result and captured inputs. Special ECU types remain outside the Go support gate.

### Injector override write foundation

The EXE Off/On handlers call `550a1c` with code `0x200|172`. That helper selects
legacy DLL slotb8 (`419848`) or version2 slot15c (`419998`). The legacy word
command is12, IDac, then low/high mask bytes; version2 uses13, IDac, bank00,
then low/high bytes. DLL `416fb4..417001` confirms low-byte-first buffering.
Normal mask zero is `12 ac 00 00 be`; selecting wireE/display2A is
`12 ac 10 00 ce`. Version2 selection is `13 ac 00 10 00 cf`.

Write success is an empty `53 00 53` response. This is independently observed
29 times for command12 configuration-name writes in the official capture;
**no injector-mask write was captured**. Native `41994f..419978` reads the ACK,
one count byte and checksum. The new internal `WriteInjectorOverrideMask` API
requires this validated empty response, rejects unknown bits/versions before
transmitting, and exposes no arbitrary parameter write. Unit tests cover all
echo modes, fragmented I/O, fixed legacy/version2 vectors, bad checksums,
negative/truncated responses and unexpected payloads. They do not prove ECU
state changed. The GUI now implements readback, exclusive ownership, timed
restoration, action evidence and disconnect handling through the acquisition
owner. The CLI has no actuator command. No physical ECU write has been sent
by Go.

### Fault clearing

The Clear Errors handler `4a91f0` calls `505724` with group1, indexes0..4 and
value0. For the normal profile (`object+3d1=0`) the helper uses record29 from
`c2fd40`; the alternate profile uses record57 (`c2fdb0`) and is not enabled by
our session. Runtime initializer `432874..432890` fills the two record-ID tables
at c2fccc/c300cc with0..255. `5056b4` rereads vector29 after every element write.

Element writes use `550b1c`, DLL vtable slotbc (`419dfc`) or v2 slot164
(`419f58`). A legacy byte element clear is `12 1d INDEX 00 CHECKSUM`; version2
is `13 1d 00 INDEX 00 CHECKSUM`. For index0 these are `121d00002f` and
`131d00000030`. Both require a validated empty ACK.

The trailing handler call at `4a9248..4a9257` invokes property enum78 with0.
The actual two-level switch entry (`509792+4e`, case53) targets `50a1b8`, which
loads c2fe04, i.e. scalar record78, width1. It dispatches `550a1c` using scalar
byte command11 (legacy) or12 (v2): `114e005f` / `124e000060`. The complete configuration reset handler47bef0..47bfd0 now establishes record78
as the used emergency-start count; see `emergency-start-counter.md`. Its scalar
getter is an unscaled byte. On a nonzero-to-zero change, the setter also clears
metadata53[0] bit7 when set, preserving sibling bits/bytes. Both the independent
reset and fault-clear workflows now verify this dependency. Captured read `084e56` returned00 once. **No fault-clear writes were
captured or sent to the car by Go.** The separate hours-reset handler `4a9290`
writes records59/60 and indexed86; our fault-clear path never writes them.

The session restricts clearing to the captured identification0038340b, refuses
active injector overrides, and requires the controller to durably save a prepared
diagnosis action before any write. Every write/ACK and intervening vector read is
retained; final diagnosis is refreshed. A transaction error ends the stream and
leaves an incomplete action rather than retrying. JSONL uses diagnosis_action
records with before/after raw parameter evidence; replay recomputes labels and
counters from those parameters. Acknowledged clearing is not a repair verdict;
active faults may remain or reappear. Offline framing, failure, persistence and
simulator tests are evidence for implementation, not hardware validation.

### ECU operating time

`4aa8b1..4aaa37` computes the gas display; `4aaaed..4aac6b` computes petrol.
The diagnosis field table associates object440 with `LabelTGas` and444 with
`LabelTBenz`. The decoded units are:

```text
gas minutes    = uint16LE(scalar59) * 20 + uint16LE(element86[0]) / 60
petrol minutes = uint16LE(scalar60) * 20 + uint16LE(element86[2]) / 60
```

The divisions above are integer divisions. Getter `5087be/5087fc` multiplies
the coarse words by20; element getter `50940f..509457` divides the seconds
word by60. The UI then divides total minutes by60 to format hours/minutes.
Captured reads:59=`730f`,86[0]=`8000`,60=`570a`,86[2]=`f503`. These produce
79102 gas minutes (1318h22m) and52956 petrol minutes (882h36m). Wire reads are
`08 3b 43`, `09 56 00 5f`, `08 3c 44`, `09 56 02 61`.

Desktop diagnosis polls these at the established three-second cadence and
retains each indexed raw reply with its timestamp. Both components are required
for a fuel's total; older recordings without either are unavailable, not zero.
These are ECU counters, not independently verified vehicle lifetime or service
intervals. No rollover unwrapping is attempted. Counter resets are not exposed.

## Main telemetry: packet 1

`StreamDati` form metadata declares these offsets relative to **payload byte
zero**, excluding status, length and checksum. Its active packet fields use a
100ms refresh interval. `TAebPacketData.UpdateData` at EXE `0x8d2650` confirms
the width/signedness and payload offset interpretation. Its internal extra
four-byte prefix belongs to the refresher's buffer, not the wire payload.

| Offset | Width | Field | Conversion/status |
| --- | --- | --- | --- |
| 0 | u16 LE | RPM (`Giri`) | raw RPM |
| 2 | u8 | Lambda 1 voltage | raw × 5 / 255 V |
| 3 | u8 | MAP sensor | calibration-dependent; retained raw |
| 4 | u8 | Lambda max | raw × 5 / 255 V (callback at `54ed28`) |
| 6 | u16 LE | Gas injection time | raw × timebase / 1,000,000 ms |
| 8 | u16 LE | Petrol injection time | same scale |
| 10 | u8 | Filter zone | raw; metadata callback is not activated formula/custom |
| 11 | u8 | Status flags | native fuel-image logic below; raw byte also retained |
| 12 | u8 | Reducer temperature | sensor-curve-dependent; retained raw |
| 13 | u8 | Fuel level sensor | retained raw |
| 14 | u16 LE | Gas pressure | raw / 1000 bar |
| 16 | u8 | Gas temperature | sensor-curve-dependent; retained raw |
| 17 | u16 LE | Manifold pressure | raw / 1000 bar |
| 19 | u8 | Battery ADC | configuration-dependent; retained raw |
| 20 | i8 | Gas correction | retained raw |
| 21 | u8 | Lambda 2 voltage | raw × 5 / 255 V |
| 24 | i16 LE | Bank 2 gas injection time | signed raw × timebase / 1,000,000 ms |
| 28 | i16 LE | Bank 2 petrol injection time | same scale |
| 30 | u8 | Pump PWM | retained raw |

Unknown/reserved bytes are preserved in the raw packet. Shorter firmware
variants are accepted down to 20 payload bytes; later fields are optional.
Do not infer oxygen equivalence ratio or mixture from these voltage fields.

Native conversion callbacks: `TInj2` at `54eac0`, `TInj` at `54eb0c`,
`TInjBenz` at `54eba8`, `TInj2Benz` at `54ebf4`, lambda at `54eb58`/`54eb80`.
Pressure divisors are declared directly in the embedded form's `Coeffs`.

## Per-channel petrol and gas: packets 4 and 5

EXE `FormDiagnosi.TimerTempiTimer` begins at `0x4a7158`:

- `0x4a7200`: requests packet **4** through VMT slot `ac`.
- `0x4a7223` onwards: maps the first ten unsigned LE words to internal controls
  `LabelTimeInjA`, B, C, D, E, F, G, H, I, L, under `PanelIniettori` /
  `LabelInjBenz` (petrol).
- `0x4a81af`: requests packet **5** through the same packet-read slot.
- `0x4a81d2` onwards: maps the same offsets to `LabelTimeA` through L under
  `PanelEsclusione` / `LabelInjGas` (gas).
- Before both reads, the app initializes a 40-byte destination to `ff` and
  supplies 40 as its capacity. Only the first ten timing words are currently
  mapped in the client; extra response bytes remain available in raw capture.
- Each displayed time checks for **`0xffff` = unavailable**. This is represented
  as JSON `null`, never a zero timing or 167.77ms event.
- The embedded `TimerTempi` interval is **50ms**. Actual throughput includes
  the sequential read latency and any app scheduler delays.

| Payload offsets | Internal control ID | App display group/channel |
| --- | --- | --- |
| 0–1 | A | 1 A |
| 2–3 | B | 1 B |
| 4–5 | C | 1 C |
| 6–7 | D | 1 D |
| 8–9 | E | 2 A |
| 10–11 | F | 2 B |
| 12–13 | G | 2 C |
| 14–15 | H | 2 D |
| 16–17 | I | 1 E |
| 18–19 | L | 2 E |

The IDs A–I,L are internal control names, not all literal harness labels.
`FormDiagnosi` declares two visible A–E groups: upper white-font labels at
top75..155 and lower black-font labels at185..265, identically in petrol and
gas panels. `LabelE`/`LabelInjE` captions are A, `LabelI` captions E and `LabelL`
captions E. The decoder now exposes this distinction. Group numbers are app
display groups, not verified physical engine banks, cylinder numbers or firing
order. Vehicle wiring evidence is still required for physical mapping.

## Timing scale and timebase record 121

The display routine loads a value through EXE `0x507108` from the data module's
field `0x2358`, divides by float **4000**, multiplies by double **0.004**, then
multiplies the raw timing. Constants are at `0x4a91e4`/`0x4a91e8`; the main
telemetry callbacks use the same constants. Therefore:

```text
milliseconds = raw × timebase / 1,000,000
```

The field is initialized to **2560** at `0x4fb8f0`, with fallback initialization
at `0x50d55c`/`0x50d590`. It can be read as a 16-bit scalar at `0x50d56f` via
the code held in global `0xc2feb0`, OR'd with width flag `0x200`.
EXE `0x432874` initializes the record-code table at `0xc2fccc` to identity
0..255; `(0xc2feb0 - 0xc2fccc)/4 = 121`. Thus the monitor reads parameter
**121 (`79` hex)** to obtain the timebase, rather than assuming a constant.

At timebase 2560, one tick is **0.00256ms**; raw 1250 is **3.2ms**, raw 2000
is **5.12ms**. A user override is recorded explicitly in each snapshot.

## Formula fields and unresolved conversions

`TLinearTransformation.Transform` at EXE `0x8d4310` confirms the four
coefficients implement `(a*x+b)/(c*x+d)`. `read-field` applies it for
`ttFormula` and preserves the declared measurement-unit identifier. It does
not label a default/unassigned unit as milliseconds or percent.

`ttCustom` fields retain raw values plus their callback name. The named main
telemetry decoder implements the timing/lambda callbacks above. The context-aware monitor/report now implements established sensor-curve
selection/interpolation, default battery scaling and MAP calibration, described
below. Remaining work includes custom battery profiles, other ECU-type sensor
selection, additional status semantics and dynamically built configuration reads.

## Capture and report interpretation

A monitor snapshot reads 1, 4 and 5 sequentially and stores a host receipt
timestamp for each packet. It is not a simultaneous sample or cycle-by-cycle
injector trace. The report shows the largest packet skew and observed median
snapshot rate. It computes channel spreads and gas/petrol pulse-width ratios,
without claiming injector faults or suggesting fuel adjustments.

The report recomputes numbers from raw packets when loading a JSONL capture.
Its offline charts support channel/fuel toggles, time-window selection,
per-snapshot hover, window statistics and CSV export. Missing channels remain
gaps. No third-party script or network service is used.

## Validation and outstanding work

- Go tests cover fragmented I/O, echo modes, error statuses, truncated payloads,
  checksum overflow, known wire vectors, timing/offset mapping, unavailable
  channels, signed bank values, formula conversion and HTML script escaping.
- Native macOS serial exchanges have been exercised against a pseudo-terminal
  emulator, including versions 1/2, all three echo modes, automatic timebase reads,
  typed monitoring and termios
  restoration. These are synthetic tests, not evidence of ECU compatibility.
- HTML generation and JavaScript syntax were checked. Browser visual preview
  of local files was blocked by the browser tool's URL policy; no workaround
  was attempted.
- Still required: direct Go-client ECU verification and running-engine values
  matched against the Windows display, harness-to-cylinder mapping, and the
  remaining configuration-dependent conversions.

## Hardware session and saved configuration

Captured 2026-11-08 10:48:28–10:51:57 UTC, engine off, adapter
`cu.usbserial-A50285BI`, 9600 baud. Official AEB identification returned
`00 38 34 0b`; its screen showed firmware 11.52 and LPG. The saved `.ml8`
configuration reports `Generale.Centralina=MODELLO_2568D` and vehicle label
`PRADO 07 4LTR`. This is the app's model identifier, not an independently
verified marketing part number. Vehicle metadata such as displacement and
cylinder-description fields include defaults and do not establish wiring.

The capture importer validates request sums, exact buffered request echoes,
response lengths and sums: **2,165 exchanges, zero rejected**. This includes
negative replies, not just successful reads. The session contains 251 distinct
successful read requests: 78 scalar, 57 vector, 53 vector element, 59 matrix row,
4 packet IDs (1,4,5,8). They form the embedded `prado_reads.json` profile;
`dump` checks identification/protocol before repeating those reads. No write
request is included. A regression test compares the emitted request-stream
SHA-256 to the captured stream after deduplicating successful reads.

Packet 1 was 30 bytes, so pump PWM at offset 30 is absent. Packets 4/5 were
16 bytes: `000000000000ffff000000000000ffff`. A/B/C and E/F/G were present at
zero; D/H were unavailable; I/L were omitted. This is why the decoder accepts
short even-length channel packets rather than requiring 20 bytes. Scalar 121
returned `00 0a` (2560). There were 26 complete fresh packet groups; no running
injection measurements were captured.

Saved files begin `ENCRYPTED_MLTP_FILE\r\n`. Native routine `4ff7a0` decodes
bytes with a key-byte shifted by index modulo 5; `Prt0` lines enter a feedback
mode using the previous decoded byte and a decrementing byte counter. After a
feedback CRLF, the native decoder consumes two normal-mode lookahead bytes.
The implementation reproduces that behavior and validates the resulting INI.
This format supplies no integrity checksum.

Native encoder `4ff4fc` is now reimplemented alongside the decoder. At
`4ff709..4ff761` it writes an additional normally encoded CRLF after each feedback
line; those are the decoder's discarded lookahead bytes. The byte counter carries
across feedback lines. Encoding the decoded file saved by AEB reproduced all
47,797 original bytes, SHA-256
`51cbc5b4782a148562a4ae81fd7daa6e74a70193cedfceb98f766321008979fa`.
Recheck locally with `go run ./research/check-config-codec Resources.dll saved.ml8`.
This verifies file encoding, not complete live configuration export.

The native serializer links INI keys to object fields and separate wire reads.
For example, `52cd2c..52cdf3` writes these `Generale` keys through integer writer
`4fdec4`, in order: `OffsetMapInterno`, `PendenzaMapInterno`, `OffsetMapEsterno`,
`PendenzaMapEsterno`, `OffsetDiff`, `PendenzaDiff`. Their object offsets are
`1e6c,1e70,1e74,1e78,1e7c,1e80`. The sibling read branch at `52cc28` reads vector
record120 through `55086c` with native descriptor `6700`, into offset `1e6c`.
The six words therefore map directly to those six keys. The file-reading branch
uses `4fd928`; mode bit2 selects ECU reading and bit4 selects INI writing.
Key strings are UTF-16LE in this executable. Other serializer blocks, loops,
conditional branches and defaults still need recovery before complete export.
The reproducible isolated serializer trace now reconciles all2,364 saved key names
and supplies candidate read bindings; see `../research/config-schema.md` for its
coverage and remaining conversion/default verification requirements.

The key used by this file operation comes from Resources.dll `_GetPass`
(`401e18`), initialized by `401614` using cumulative addition of bytes at
`50717e`. EXE `4336f1` binds that export to `b5d26c`; constructor `4f6bbe`
passes it to `4ff4b0`. The decoder requires the researched Resources.dll hash
`eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e`.
It reads only the required file-format data and never loads the DLL.
The saved file decodes to 34 INI sections and 2,364 settings. Its calibration
parameters match captured vectors 120, 138 and 139.

## Fuel-state display logic

`56f30c` extracts packet-1 byte 11 bits into the fuel-image state; `56f42c`
selects the connected app's image: bit `80` clear means inactive/disconnected
image; otherwise bit `10` means gas; otherwise bit `08` means waiting; otherwise
petrol. Gas takes priority over waiting. The decoder calls the first state
**inactive** because this alone does not establish ignition state. The app also
uses its host connection flag to select the disconnected image. Snapshot mode
assumes an established connection. Report filtering breaks lines across omitted
mode samples, so filtering does not join petrol/gas segments across each other.

## Native read inventory

The reproducible helper-call inventory contains 321 call sites: 285 scalar/vector,
35 element/row and one matrix-element call. Every wire record ID is recovered;
314 complete packed type/count codes are locally resolved. Seven calls have
runtime array counts (the count does not change the request bytes): `50e831`
ID55, `50ed2e` ID61, `50f4d9` ID127, `50fe12` ID84, `52928a` ID113, `52aedb`
ID115, `54e26a` ID84. This is a helper-call inventory, not a claim that all
indirect app logic or optional screens have been exhaustively exercised.

## Configuration-assisted MAP conversion

`report --config DECODED.ini` applies callback `54ec88`. Capability Flag1 bit3
selects `(raw*1000/1020+10)/100` bar. Otherwise vector120 indices2/3, saved as
`OffsetMapEsterno`/`PendenzaMapEsterno`, give
`(2*raw*slope/1020+offset/10)/100` bar. The raw byte is retained. Each calculated
value carries the model identifier of the selected config. This selection is
explicit: snapshots do not yet contain an ECU identity that could verify the
config automatically. The report omits this series without a config and fails
on missing required calibration fields. Temperature and battery can now use raw calibration context; see below.

## Temperature and battery calibration context

Snapshots can retain identification and raw timestamped parameter replies in
`context`. `monitor --read-calibration` uses the captured ECU profile and fails
if identification differs. Replay imports context from the official-app session;
report generation recomputes derived values from raw packets/context. Missing
context leaves conversions absent. This avoids hardcoding the user's sensor
choice or treating a cached decoded number as evidence.

- Scalar134 contains sensor selection: low5 bits reducer, next3 gas.
- Vector3 is two uint16 capability words. Second word bit2 selects a custom
  gas curve; its mere presence in a saved config does not activate it. Call
  `503ee6` passes feature10 (`4ffec2`) to gas setup `504740`.
- Custom gas vector138 signed bytes: index2 temperature step,3 base,4 point
  count. Vector139 supplies up to30 descending ADC points.
- Static reducer types0..6 and gas types1/2 use the resistance tables described
  in `research/extract_sensor_curves.py`. Table ADC is
  `trunc(255*resistor*tableValue/(pullup+resistor*tableValue))`.
- For this ECU type38/app build, type0 selects the default48-point curve,
  base−55°C, step5°C, resistor/pullup4700Ω. Reducer selection at5040ab queries
  an unimplemented personalization code2000 (empty string =>false). Gas default
  code1000 returns an empty list at Resources507242; SubCliCode returns0, so
  its special-brand branch is false. Sensor134 is supported, avoiding the
  legacy unavailable-sensor override at50475d. Other ECU-type temperature
  profile selection is explicitly left unresolved in the decoder.
- Interpolation `4f61f8` (reducer), `4f6454` (gas) extrapolates endpoints and
  uses midpoint index for duplicate ADC points. Native cast `ad711c` sets x87
  RC=11 and truncates toward zero. Temperature callbacks `54ec40`/`54ec64`
  apply that cast. Integer-rational evaluation avoids Go float64 cancellation
  errors at exact degree boundaries.
- Feature vector194 expands bytes into int32 destination23c8. Byte12 therefore
  lands at23f8; bit0 plus host enable byte2440 gates custom battery scaling
  (`507c90`). The captured bit is clear, independently establishing the default
  branch. `54f9d0` uses ADC/255*5*3 V except type5d/5e/63 use multiplier4.
  Identification is written at20d4 (`4fd667`), so type20d5 is ID byte1.
  Custom battery factors remain unresolved and are not silently replaced.

The original pure arithmetic routines were executed using an isolated 32-bit
Go/Wine harness: no EXE entrypoint, initialization, imports, UI or serial code.
The harness maps and relocates the hash-checked image, supplies globals/objects,
and calls original interpolation/cast and battery/MAP callbacks. The fixture
`testdata/native_sensors.json` contains 7,168 reference results: 10 curves ×2
routines ×256 ADC values,4 battery types ×256,4 MAP calibrations ×256. Tests
compare every temperature result exactly and voltage/pressure within1e−12.
This validates arithmetic, not original curve selection initialization or
physical sensor calibration. Reproduction is documented in nativecheck/README.

The engine-off capture has raw temperature0, outside the default curve's ADC
range2..252. The app's extrapolated value is177°C; it is retained and flagged,
then omitted from the physical temperature chart. It is not a temperature
measurement established by this session. Battery ADC is0 and the ECU mode is
inactive. Running-state verification remains necessary.
