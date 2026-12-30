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
**← Connections** cancels and keeps the adapters connected. To review,
open **Diagnostics → Overview** and select a row, or use **Copy all JSON**.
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
   repeat them. **Stop watch** ends the loop. **← Connections** cancels a
   pending read or watch and leaves the adapters connected.

**Live engine** is the background sampler. Hide it for more space without
stopping collection. Each reading expires separately.
The results below it are timestamped snapshots. A scan can slow normal
polling. **Other ECUs** and **Airbag SRS** temporarily switch the K-line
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
| Other ECUs | Select one controller. The reader checks support, requests codes and reads recognised data groups advertised by that controller. |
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
| `40` | Body | Two initialisation failures. Buckle, brake, door, lighting, mirror and wiper inputs remain unverified. |
| `29` | ABS / VSC | Two support pages, code count, code list and eight data groups received. ID `30` was advertised and will be requested as raw data on a new read. |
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
  `01A0` supplied only `E0 C1`. A missing part of a support map cannot rule
  out ATF or cruise data. Use the separate **ATF & cruise** scan to check.
  The automatic scan never fills the missing bytes with zeros.
- `01D1` has a matching EGR enumeration in both catalogues. `01DA` and
  `01DB` use Japanese VVT definitions as candidates. The European files
  only label the individual bytes. Printable `01D3` bytes and set `01D8`
  bits have no verified vehicle-specific meaning. `01CB` remains raw.
- The ABS and suspension readers compare `21E1` with the number of `13`
  code pairs. Agreement cannot establish when a code was set. The ABS
  steering angle can return the limit of its display range. Treat that
  value as unconfirmed. See Toyota RM990E
  [steering angle checks](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_0784.pdf).

### Body switches

Choose **Other ECUs → Body → Read switches · 21E2** for the single direct
request. This also works as an independent check when a controller does
not supply a usable availability mask.

On 30 December 2026 the ELM returned `BUS INIT: ...ERROR` on the first
request to both body and driver door after about 2.82 seconds. The adapter
had accepted all the setup commands. No switch data was received.
The Toyota wiring diagram EWD527E, page 282, shows the body ECU on the
diagnostic line. The driver door is on the body network. See RM990E
[multiplex pre-check](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1823.pdf).

Only that standalone initialisation error on the first body or door request
triggers one retry. Both catalogues have longer timing values for these
controllers. The retry uses `ATST50` and `ATAT0` for a fixed 320 ms response
timeout and `ATKW0` for legacy keywords. These ELM settings are experimental.
The database values do not specify the exact cause or an ELM command.
The journal includes both attempts. Each frame must still pass all address,
service and checksum checks. Normal engine setup resets the adapter.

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
code mappings, status enumerations and body switch offsets.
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
