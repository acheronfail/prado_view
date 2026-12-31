# Prado 120 diagnostics

This profile targets a 2004 Australian Prado Grande with the 1GR-FE petrol
V6, A340F four-speed automatic and OBD-AUS Bluetooth adapter. It uses the
existing Bluetooth connection directly. Techstream and a J2534 driver are
unnecessary.

## Read all systems

Park with ignition on, engine off and any diagnostic jumper removed. Close
other OBD apps, select **Connect OBD** and wait for live data. Choose
**Read all systems** on Connections or in Diagnostics. No gas ECU is needed.

The overview tracks ten steps across six addresses, one at a time.

1. Read the powertrain, including sensors, codes, freeze frame, Toyota
   data, monitor tests, vehicle information and adapter voltage. Check ATF
   and cruise separately if the support pages missed them.
2. Read ABS / VSC, suspension, body and driver door. Check body switches
   directly if the body capture did not include `21E2`.
3. Read SRS codes, the two lists, the ID mask and the recognised data
   groups it offers. This scan cannot authorise a clear.

A failed controller remains visible. The next step waits for the same
adapter to resume engine polling. **Cancel scan** keeps earlier results.
**Connections** cancels and keeps the adapters connected. To review,
open **Diagnostics → Overview** and select a row, or use **Copy all JSON**.
A completed scan groups replies by controller and counts a repeated code
once per controller. Select **Systems with codes only** to narrow the list.
Expand **All 10 scan steps** for the individual captures and skipped reads.
The overview holds the latest scan in memory. The [journals](#recording)
share a unique `All systems` label for each run, including partial runs.

## Take a single capture

1. Park the vehicle, close other OBD apps and turn the ignition on. In
   **Connections**, select the adapter and choose **Connect OBD**. Wait for
   engine data, then open **Diagnostics**.
2. Choose **Powertrain → Read powertrain** or pick a smaller group. Add a label to
   distinguish captures. Requests run sequentially. The values in one
   capture can be several seconds apart. The pinned bar shows the active
   request, elapsed time and completed count while you scroll. The total
   depends on support pages returned during the read.
3. Search by signal, code, request or reply. Expand any row for the actual
   adapter lines, data bytes, bits and timestamps. **Compare** can use an
   earlier capture from the same adapter and ECU. Use the code shortcut to
   show the matching replies or **Unavailable** to investigate failures.
   **Changed** filters the replies. An XOR mask shows which data bits changed.
4. Select up to eight returned engine PIDs and choose **Start watch** to
   repeat them. **Stop watch** ends the loop. **Connections** cancels a
   pending read or watch and leaves the adapters connected.

**Live engine** is the background sampler. Hide it for more space without
stopping collection. Each reading expires separately.
The results below it are timestamped snapshots. A scan can slow normal
polling. Body, chassis and **Airbag SRS** reads temporarily switch the K-line
target, then restore engine polling. Gas ECU logging continues throughout.

## What the car can report

| View | Requests and interpretation |
| --- | --- |
| Codes & freeze frame | `0101` shows the engine light and emissions count. `03` reads stored emissions codes, `07` pending codes and `13` a separate Toyota list. `02` reads frame 00 only when the ECU supplies a cause. |
| Sensors & readiness | `01` support pages, fuel loops and trims, airflow, coolant, speed, RPM, load, throttle, oxygen and air/fuel sensors, catalyst temperatures and monitor readiness where supported. |
| Toyota data | Additional `01` pages from `0180` through `01E0`. Examples include gear, lock-up, SP2 and NC0 speed, brake and selector inputs, injection duration, VVT and A/C signals. |
| ATF & cruise | Optional direct reads of `01B4` and `01B6` when the engine returns a short `01A0` map. These requests can still return NO DATA. |
| Monitor tests | `05` for indicated oxygen sensor locations and `06` for component tests. The Toyota completion flags in `01EC` and `01F6` are separate from standard readiness and test results. |
| Vehicle & adapter | `09` identification, calibration and counters. The adapter reports its own identity, protocol and supply voltage. The VIN may be included in the journal. |
| ABS / VSC, Suspension, Body, Driver door | Select the controller directly. The reader checks support, requests codes and reads recognised data groups advertised by that controller. |
| Airbag SRS | See [SRS captures, list selectors and clear safeguards](prado-srs.md). |

**Read powertrain** covers the engine ECU only. No scan clears codes, changes vehicle
settings or runs actuators. The existing SRS clear action requires separate
confirmation. Readiness, emissions codes and SRS history are different
sources of information.

- **Received** includes validated raw replies. **Raw only** means that the
  data has no sufficiently reliable interpretation.
- **Candidate** marks an interpretation from a Toyota profile that may vary
  with equipment, market or build. A switch bit can be present on a vehicle
  without that option.
- **Unavailable** includes missing, rejected, malformed and incomplete
  responses. Check the individual reply for the reason. A silent controller
  does not establish that there are no faults.
- **Support gaps** groups explicit unsupported replies (negative response
  codes `11` and `12`) and silence also observed in both 30 December
  reference sessions. The latter requires the same `0100` mask (`BF 9F A8 91`)
  and NO DATA on `0180`, `0600`, `050001`, `050002`, `050010` or `050020`.
  For `03` it also requires a zero emissions count in this scan's `0101`.
  The 31 December scan added six silent reads, `01B1`, `01B7`, `01B8`,
  `01BC`, `01BD` and `01BE`. For these, both the same `0100` mask and
  the short `01A0` reply `E0 C1` must match the recording.
  The app sends these requests on each matching scan. Silence never establishes
  lack of support. The journal keeps the original status and adds an
  `availability` field. Initialisation failures remain separate.
- **Supported IDs** shows the returned availability bytes. A controller
  can advertise identifiers without a reviewed Prado mapping. The app
  lists any skipped `21` requests next to the mask.

## Controller evidence

Both local EU catalogues contain a GRJ entry for the slow-init profile with
engine address `13` and a 9600-baud link. This matches the recorded Prado
connection. The catalogue match cannot identify the VIN or confirm
installed equipment. Addresses and commands below are hexadecimal.

| Address | Controller | Evidence on this car |
| --- | --- | --- |
| `13` | Engine, transmission and cruise | [Engine polling](../research/obd-aus-20261116/README.md), support masks and [A/C signals](../research/obd-ac-20261116/README.md) captured. Other Toyota fields are provisional. |
| `58` | Airbag | [Validated snapshot](prado-srs.md#2004-prado-grande-capture), four-byte ID mask and two replies that omit the requested list selector. |
| `40` | Body | Both the normal and direct switch reads failed to initialise. Buckle, brake, door, lighting, mirror and wiper inputs remain unverified. |
| `29` | ABS / VSC | Two support pages, code count, code list and eight data groups received. An additional ID `30` returned the text `60230`. Its meaning is unknown. |
| `38` | TEMS / rear air suspension | One support page, code count, code list and ten data groups including height, damper, voltage and switch readings received. |
| `A1` | Driver door | Initialisation failed. Window, mirror and switch data remain unverified. |

The non-engine reads use a fixed address, 9600 baud, five-baud initialisation and
header checks for target, source, length and checksum. There is no address
sweep. The powertrain reader uses the existing engine profile with headers
off and checks service, identifiers, lengths and message order.

### Reading a short or missing response

- The 2004 ECU returned `41 01 00`. Byte A gives the lamp state and stored
  emissions count. Missing readiness bytes stay unknown. If `03` gives
  NO DATA, the summary identifies `0101` as the count source. The engine
  `13` reply with three empty pairs is interpreted only when the same scan
  also received both zero counts in `01E1`.
- The ECU answered `01C0` and `01E0` even though `0180` was silent and
  `01A0` supplied only `E0 C1`. The direct ATF and cruise reads both worked.
  For this exact short response, **Read powertrain** and **Toyota data**
  also check nine more entries found in both P3 catalogues. They cover
  injection volume (`01A9`), judder (`01B1`), accelerator and throttle
  (`01B2`, `01B3`), lean sensors (`01B7`, `01B8`), shaft speeds (`01BC`,
  `01BD`) and oil pressure (`01BE`). These are experimental on this car.
  The support map stays unchanged. A full map still controls its own reads.
- The morning scan received `01A9`, `01B2` and `01B3`. Both P3 catalogues
  scale `01A9` as AB ÷ 32,000 mL. The recorded `13 77` gives 0.15571875 mL.
  The injection interval is unknown, so this cannot give fuel consumption.
  `01E4` reports a separate duration in milliseconds.
- Only when `0100` matches, `0180` returns NO DATA and `01A0` returns
  `E0 C1`, the app also tries `0181`–`0189`, `0194`, `0195` and `019B`.
  These cover voltage, injector pulse, fuel corrections, knock feedback,
  requested power, run flags, pedal, throttle and ambient temperature.
  A full bitmap or a negative response to `0180` disables this fallback.
- The overview compares engine `010C`, ABS `210B` and suspension `2107`
  with separate request times. Both catalogues give 100 rpm per count
  for suspension, consistent with the 25,500 rpm upper limit in RM1017E
  05-258 onwards. The morning samples of 1431.25, 1434 and 2100 rpm
  differ. Keep the TEMS value provisional until checked at stable speed.
- `01D1` has a matching EGR enumeration in both catalogues. `01DA` and
  `01DB` use Japanese VVT definitions as candidates. The European files
  only label the individual bytes. Printable `01D3` bytes and set `01D8`
  bits have no verified vehicle-specific meaning. `01CB` remains raw.
- The ABS and suspension readers compare `21E1` with the number of `13`
  code pairs. Agreement cannot establish when a code was set. The ABS
  steering response `83 FF` gives 1150.875° using the scale in both
  catalogues. The reader shows both display endpoints as raw limits.
  Neither endpoint proves the wheel position or a sensor fault. See Toyota RM990E
  [steering angle checks](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_0784.pdf).

### Body switches

Choose **Body → Read switches · 21E2** for the single direct
request. This also works as an independent check when a controller does
not supply a usable availability mask.

On 30 December 2026 the ELM returned `BUS INIT: ...ERROR` on the first
request to both body and driver door after about 2.82 seconds. The adapter
had accepted all the setup commands. No switch data was received.
The Toyota wiring diagram EWD527E, page 282, shows the body ECU on the
diagnostic line. The driver door is on the body network. See RM990E
[multiplex pre-check](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1823.pdf).

Only that standalone initialisation error on the first body or door request
starts the retry sequence. Both catalogues have longer timing values for these
controllers. The retry uses `ATST50` and `ATAT0` for a fixed 320 ms response
timeout and `ATKW0` for legacy keywords. These ELM settings are experimental.
The 22:43 scan still failed with those settings. The updated retry
reapplies the physical target, leaves 5.1 seconds of quiet time and uses
[`AT SI`](https://www.elmelectronics.com/wp-content/uploads/2017/01/ELM327DS.pdf)
to perform the five-baud initialisation separately. An OK permits the
original request after 250 ms. A lone `?` falls back to implicit init.

On 31 December the separate start also returned `BUS INIT: ...ERROR`.
Only this pair of errors triggers a final experimental fast start at the same
address and 9600 baud. Both catalogues contain `81` and `2100` templates.
They do not establish which wake-up sequence this car accepts.
The app selects temporary protocol 5 with `AT TP 5` and requests
[`AT FI`](https://www.elmelectronics.com/wp-content/uploads/2017/01/ELM327DS.pdf#page=18).
A single OK or BUS INIT success permits the original request after 250 ms.
The adapter may reject the command. The journal retains each attempt.
Only a validated KWP response can establish communication. Engine setup
resets the adapter afterwards.

EWD527E shows DLC3 pin 7 connected to Body B9-17. The driver door uses the
BEAN door bus. A failed `A1` connection alone says nothing about that bus.
**Driver door → Read via Body · 21E2** opens the independent Body capture.
Byte D carries candidate driver courtesy (bit 7) and lock (bit 0) inputs.
The [RM990E multiplex chart](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1824.pdf)
also identifies `B1211`, `B1214`, `B1215`, `B1249` and `B1269`.

A valid Body `2100` and silent `21E0` allow a direct `21E2` on the same link.
For Driver Door, a silent `2100` and a verified one-byte `21E1` count
allow the switch request `2104`. Neither fallback extends a valid mask.
The all-systems scan skips the extra Body step if it already tried `21E2`.

The two databases agree on the driver switch at `B.7` (mask `80`) and
passenger switch at `B.6` (mask `40`). A is the first data byte after
`61 E2`. The labels On and Off show bit states. Physical polarity, equipment
and whether this ECU reports these signals on this car remain unverified.
The same `21E2` request at the **airbag** address has a different definition.
A buckle input and the [seat rail position sensor](prado-srs.md#buckle-and-seat-position)
are separate circuits.

In this simulated example, byte B changed from `40` to `C0`. The app
highlights the driver input because only bit 7 changed. Expand **21E2**
to see both replies and the difference mask `00 80 00 00`.

![Simulated Prado View body captures with the changed driver buckle bit highlighted](prado-body-switches.png)

## Recording

**Copy JSON** copies the selected result and adapter transfers. The UI
retains up to 30 ordinary scans and 60 watch samples in memory. The journal
retains all operations, including incomplete reads.

Under the [app data directory](gui.md), keep `sessions/diagnostics/` beside
the telemetry file. Powertrain, other controllers, SRS data and SRS lists
use `<session>.obd.jsonl`. Original SRS operations use
`<session>.srs.jsonl`. Without an active recording each operation gets
an `unrecorded-…` journal.

Group lines by `operation_id`. Each operation starts with the request plan,
adapter and session. Timestamped `tx` and `rx` events preserve exact hex
and text, including interleaved trim polling. The `result` line contains
parsed fields, code candidates, request timings, adapter lines and errors.
Review labels, Bluetooth identifiers and vehicle information before sharing.

## Reproduce the database check

The optional [comparison script](../research/prado_techstream.py) needs
Python 3, `bsdtar` and [unshield 1.7.0](https://github.com/twogood/unshield/releases/tag/1.7.0).
It reads the local install packages as archives, extracts selected database
files temporarily and runs no installer. Both input directories and packages
stay out of the app and Git.

- `research/techstream/Techstream 9.10.037.rar`
- `research/techstream/GTSplus-v2025.04.001/EU/Setup_DB.exe`

```sh
python3 research/prado_techstream.py
python3 research/prado_techstream.py --field 40:21E2
python3 research/prado_techstream.py --field 13:01B4
python3 research/prado_techstream.py --field 13:01DA
```

Alternatively, pass `--extracted OLD_EU_DIR NEW_EU_GEN_DIR`. Each directory
must contain the selected `.ddb` files. Add `--japanese OLD_JP_DIR NEW_JP_DIR`
for the VVT cross-check. The normal archive check includes both regions.
The script checks the GRJ profile, routes, timing fields, read templates,
code mappings, direct engine read layouts, steering scale, status enumerations
and body switch offsets. Include `A_B_P4.ddb` in both extracted directories
for the additional SRS layout check.
It compares the two data lists by label, identifier, bit
range, scale and unit. The matching field count includes variants and
options beyond this vehicle. A numeric scale lists numerator, denominator,
offset, signedness, decimal places and unit. For byte-aligned numeric fields
the candidate calculation is `(raw × numerator / denominator + offset) / 10^places`.

### References

- [OBD2 Australia's early Prado setup](https://obd2australia.com.au/2004-2006-toyota-prado-working-with-obd2/)
  and the [ELM327 data sheet](https://www.elmelectronics.com/wp-content/uploads/2017/01/ELM327DS.pdf)
  describe initialisation, headers and adapter response handling.
- [SAE J1979, May 2007](https://yabb.autonerdz.com/yabbfiles/Attachments/1979v3.pdf)
  section 6 and appendices A, B, C and G cover the legacy OBD messages.
  This vehicle predates later CAN monitor layouts.
- Toyota RM1017E covers [1GR-FE readings](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm1017e/m_05_0007.pdf),
  [engine codes](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm1017e/m_05_0022.pdf),
  [A340F](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm1017e/m_05_0282.pdf),
  [cruise](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm1017e/m_05_0408.pdf)
  and [TEMS](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm1017e/m_05_0258.pdf).
- Toyota RM990E covers [ABS and VSC](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_0730.pdf),
  [body and door systems](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1657.pdf)
  and the SRS code chart on pages 05-1128 through 05-1131.
  The manuals describe signals and ranges. The wire locations come from
  the catalogue comparison and recorded exchanges.
