# Prado 120 SRS snapshot

Each **Read SRS once** request is read-only. The GUI offers a separate
experimental clear action on the connected OBD-AUS adapter. A 2004 Australian Prado Grande returned three valid SRS
responses at address 58. Their interpretation is still experimental.
OBD2 Australia [advertises engine/general faults only](https://obd2australia.com.au/product/obd-aus-bluetooth-scan-tool-obd2-scan-tool/).

## First test on a Mac

Build Prado View on a Mac with Xcode Command Line Tools, Go 1.25+, Python 3
and Node 22.18+ with npm. Run these commands from the repository root.

```sh
go mod download
python3 scripts/build-gui.py macos
open bin/PradoView.app
```

1. Park, turn the ignition off, remove the TC–CG jumper and plug in the
   OBD-AUS. Close other OBD apps. Turn the ignition on with the engine off.
2. In **Connections**, select OBD-AUS under **OBD adapter**. Allow
   Bluetooth access if prompted. Choose **Connect OBD** and wait for live data.
   Choose **Diagnostics → Airbag SRS**. Both adapters stay connected.
3. Choose **Read SRS once**. Engine polling pauses for the snapshot and resumes
   automatically. LPG logging continues. **Cancel read** stops the pending
   read. **Connections** also returns to adapter selection.
4. Keep the full result, including raw frames or the exact error. Compare
   any candidate codes with the SRS lamp. Do not use this tool to certify
   a repair. Have an active SRS warning checked by a qualified technician.

For a detailed trace, quit the GUI and run the app executable from Terminal.
Use a fresh trace name for each run. The trace contains timestamped adapter
traffic, including any partial replies. The JSON result goes to standard output.

```sh
bin/PradoView.app/Contents/MacOS/PradoView obd-srs --ble OBD-AUS \
  --trace "$HOME/Desktop/prado-srs-$(date +%Y%m%d-%H%M%S).jsonl"
```

## Capture history

Use **+ Label** to name an individual read. Select a timestamp to inspect that
capture. The default baseline is the previous capture of the same kind.
Choose another baseline to compare with a specific read. The table groups captures by
adapter for the life of the app. **Copy captures** copies the current
adapter's history as JSON, including the individual transfers.
**View replies** jumps directly to the selected capture’s raw response table.

[Read all systems](prado-obd.md#read-all-systems) also adds the three-query
snapshot, list comparison and ID/data capture here. Its SRS journal start
event has `scan_only: true`. The scan invalidates any previous clear
authorisation when it reads SRS. It does not create a clearable snapshot.
Use **Read SRS once** separately after repair if clearing is needed.

Each row shows the service data and possible codes. The detail table shows
the complete frame, data bytes, binary values and an XOR mask against the
baseline. A set bit in the mask indicates a difference. Comparisons exclude
headers, positive response service, echoed local identifiers and checksums.
Negative, multiple and mismatched replies remain separate. The raw traffic
section shows each transfer with its local time, direction, text and hex.

## Check SRS IDs · 2100

This optional experiment uses the same OBD-AUS connection. While parked
under the conditions above, choose **Check SRS IDs · 2100** once. The GUI
logs one `21 00` request to the SRS ECU (58) as an `availability` operation,
then resumes engine polling. It never requests additional IDs automatically.
The check replaces any outstanding clear authorisation. Ordinary snapshots
and clear pre-checks still use the original three reads.

The Grande returned `86 F0 58 61 00 B0 FE 00 00 DD`. Only a single validated
`61 00` reply with four data bytes is displayed as a possible mask,
most significant bit first (01 to 20 hex). The last bit may indicate
another page. Keep the raw frame. A negative response, NO DATA or a
different layout is inconclusive. None of these outcomes identifies
the buckle or rail sensor without further evidence.

**Read SRS data** is a separate read-only capture. It checks `2100` again
and requests the intersection of that response with the ten IDs observed
on this vehicle, `01 03 04 09 0A 0B 0C 0D 0E 0F`. The two SRS catalogues
have no verified data-list labels for them. Compare the raw frames and
bits between two data captures. No additional IDs were read in the
original availability check. This operation uses the general diagnostic
journal and requires a new ordinary snapshot before clearing.

The 22:43 scan received all ten groups. The data view labels individual
bytes for `2101` (`00 00 00 00`), `2103` (`00`) and `2104` (`FF 00 01 00`).
A change such as `C 01 → 02` means the third data byte changed.
Both editions have a separate five-byte seat and buckle group in
`A_B_P4`. Its front buckle order is left then right. The separate
`A_B_CAN_P4` profile reverses those positions. The P3 vehicle returned
only four bytes and has no matching signal list. No seat state can be
inferred from that comparison.

The 31 December scan repeated all three short payloads above. The data
view compares each valid reply of the same length against this reference
even after restarting Prado View. For example, `C.0 1 → 0` means bit 0
of the third byte cleared. The selected capture comparison stays separate.
Groups `2109` through `210F` returned five printable bytes each. The
reader shows them as text, preserves leading zeros and keeps their raw
status. None of these groups can authorise a clear.

## Buckle and seat position

On a right-hand-drive J120 the driver's buckle connector B15 has separate
circuits. Toyota shows the warning signal at the [combination meter, C11-17](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1580.pdf)
and a [buckle input to the airbag controller](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1190.pdf)
associated with B0121/B0122. The [seat rail position input](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm990e/m_05_1251.pdf)
uses another pair of wires and corresponds to B1153. The three recorded
unbuckled, buckled and unbuckled snapshots had identical 21E1, 21E2 and 13
replies. For the separate body ECU inputs, see
[Body switches](prado-obd.md#body-switches). No live rail position bit has
been established.

## Additional lists

**Read SRS lists** asks the airbag ECU for `13 00 00` and `13 00 FF`.
Both P3 databases include these templates, with `53 00 00` and `53 00 FF`
prefixes. This Prado returned `83 F0 58 53 91 53 02` to both, exactly the
same frame as an ordinary `13`. The ECU omitted the selector. A checked
counted response or the observed `53 91 53` can still show candidate codes.
The UI retains each frame and explicitly marks the missing echo. These
replies cannot distinguish a current fault from a stored one. An empty
list or unfamiliar response also leaves fault status unknown.

The operation uses the [general diagnostic journal](prado-obd.md#recording)
and appears in the SRS history. It invalidates the previous clear
authorisation. Only a new ordinary three-request snapshot can enable clearing.

## Diagnostic journal

Look in `sessions/diagnostics/` under the [app data directory](gui.md).
For `session-XYZ.jsonl`, keep `diagnostics/session-XYZ.srs.jsonl` alongside it.
Keep `diagnostics/session-XYZ.obd.jsonl` for the additional list and data reads.
A diagnostic operation started while telemetry recording is off gets a
separate `unrecorded-*.srs.jsonl` file. Exporting a telemetry file alone
does not include the diagnostic journal. Logs include local adapter IDs,
capture labels and raw traffic. Review them before sharing.

Each line is a JSON object with a UTC timestamp and operation ID.

- `start` includes the action, label, app version, recording, adapter and
  engine state when the operation began.
- `tx` and `rx` retain individual adapter transfers as text and exact hex,
  including preflight checks, setup commands and partial responses.
- `clear_intent` is synced before the clear command. A missing result leaves
  the outcome uncertain.
- `result` includes a searchable summary, decoded report, errors and raw clear reply when
  available. For subsequent reads on that adapter, `comparison` includes
  the prior baseline and clear result with their timestamps. `frame_changes`
  lists which responses changed, matched or were missing. This association
  lasts until the next transmitted clear or app exit. The adapter ID alone
  cannot identify a vehicle.

For a quick review, open the journal in a text editor and search for
`"event":"result"`. Follow its operation ID to inspect the individual
transfers. Acknowledgement only confirms a reply from the controller.

## Compare readings after a clear request

Clearing may erase **all SRS fault history** and cannot repair a fault.
Keep the evidence needed for diagnosis before clearing. On a previous
attempt the lamp went out briefly and came back on. A lamp change alone
cannot distinguish a cleared and returning code from a persistent fault.
The 30 December captures did not include a clear request.

1. Park with the ignition on, engine off and diagnostic jumper removed.
   Keep the vehicle stationary throughout. Choose **Read SRS once**.
2. **Clear SRS codes…** appears in the **Airbag reset** row under
   **Diagnostics → Airbag SRS**. The reset message explains any missing
   prerequisite. With a complete, unambiguous read containing a candidate code, the GUI
   saves the original report as `sessions/srs-*.json` in its data directory.
   Select the latest snapshot. Additional SRS reads or a reconnect require
   a fresh snapshot. Choose **Clear SRS codes…** only after the repair and
   only if you intend to erase the history.
3. Type `CLEAR SRS` and choose **Clear all SRS codes**. The confirmation
   applies once to the latest snapshot on this connection for five minutes.
   Prado View checks speed and RPM directly, then repeats the SRS reads.
   Missing data, movement, a running engine or changed replies block the request.
4. After polling resumes, choose **Read SRS once** to compare the raw replies.
   The baseline switches to the pre-clear capture. An acknowledgement does not establish that a code was
   erased. An unchanged code could have persisted or returned immediately.
   After an uncertain outcome, read again before considering further action.

Toyota RM990E page 05-1125 describes clearing with a hand-held tester but
does not specify the wire format. Prado View uses one physically addressed
[ISO 14230-3 §8.5](https://www.internetsomething.com/kwp/KWP2000%20ISO%2014230-3.pdf#page=62)
service `14` without a group parameter. Only a single valid `54` response
counts as acknowledgement. There is no retry or alternative command.
The CLI remains read-only.

## What the snapshot means

- An initialization failure or NO DATA is inconclusive. The ECU may require
  different timing or a different interface. A negative response means
  the controller declined that request. Neither means the SRS passed.
- For service 13 the reader reports possible codes from complete counted
  pairs. It also recognises the specific uncounted reply `53 91 53` below.
  Other uncounted replies stay raw because truncated counted replies can
  have the same length.
- [Toyota RM990E, 05-1251 to 05-1260](https://www.jdmfsm.info/Auto/Japan/Toyota/Land%20Cruiser/J120%20Land%20Cruiser%20Prado%20%282002-2009%29/2002-2009%20Land%20Cruiser%20Prado%20RZJ120%20RZJ125%20TRJ120%20TRJ125%20GRJ120%20GRJ125%20Service%20Manual%20General%20%28PZ471-Z00W0-CA%29/htmlweb/rm/rm990e/m_05_1251.pdf)
  associates B1153 / 25 with the driver's seat position sensor circuit.
  This code alone cannot distinguish a sensor fault from damaged wiring.

## 2004 Prado Grande capture

The OBD-AUS identified itself as ELM327 V1.5. The following frames passed
the length, address, service and checksum checks. The SRS lamp separately
flashed 25, supporting the interpretation of `91 53` as B1153.

| Request | Complete reply | Data after the service and identifier |
| --- | --- | --- |
| `21 E1` | `84F05861E1010110` | `01 01` |
| `21 E2` | `84F05861E2010111` | `01 01` |
| `13` | `83F05853915302` | `91 53` (possible B1153) |

[Toyota RM990E, 05-1122–1123](https://www.jdmfsm.info/Auto/Japan/Toyota/Land%20Cruiser/J120%20Land%20Cruiser%20Prado%20%282002-2009%29/2002-2009%20Land%20Cruiser%20Prado%20RZJ120%20RZJ125%20TRJ120%20TRJ125%20GRJ120%20GRJ125%20Service%20Manual%20General%20%28PZ471-Z00W0-CA%29/htmlweb/rm/rm990e/m_05_1122.pdf)
describes separate present and past SRS lamp checks. It gives no mapping to
K-line identifiers. The Corolla E11 trace linked below labels E1 as current
and E2 as past, but shows only `00 00` for both. The Grande returned identical
data for both requests too. Neither example establishes which byte is a
count, a flag or a code index, or whether either identifier refers to B1153.

The [P3 database comparison](prado-obd.md#reproduce-the-database-check)
adds evidence. Both versions use a mask of `00 00 FF` for these two replies,
selecting the first byte after `61 E1` or `61 E2`. A related Toyota profile
names the equivalent fields present and past DTC counts, respectively.
Prado View displays this as **possible present** and **possible past** for
a single validated two-byte reply. For the Grande both would read 1.
Byte B remains unknown. Neither count assigns B1153 to a particular list.

To test this hypothesis, compare snapshots against independently recorded
present and past SRS codes from a Toyota diagnostic tester on the same car.
The most useful comparison is after a repair when a fault is independently
confirmed as historical only, before clearing any stored codes. Keep the
three replies and the tester's code lists together. Avoid creating a fault
for testing. The CLI exposes each validated identifier payload in
`local_data` alongside the original frames.

## Protocol evidence and limits

- The [engine session](../research/obd-aus-20261116/README.md) used an
  ELM327-compatible OBD-AUS, 9600 baud K-line and five-baud initialization.
  This mode uses the same transport but its own physical address, 58 hex,
  and tester F0. The adapter is reset with ATZ. This resets the adapter
  only. ATPC closes the protocol at the end when the transport is available.
- A [Corolla E11 technical reference](https://de.scribd.com/document/1058706421/Toyota-Corolla-E11-Diagnose-Uber-OBD)
  shows SRS reads 21 E1 and 21 E2 at 58 using a modified 35/15 ms fast
  initialization. A separate [Toyota K-line report](https://pccar.ru/archive/index.php/t-11362-p-9.html)
  lists address 58 at 9600 baud with five-baud initialization. Neither
  establishes the Prado's timing. This experiment uses only the slow
  initialization. There is no automatic fallback or permanent timing change.
- [ISO 14230-3, section 8.1](https://www.internetsomething.com/kwp/KWP2000%20ISO%2014230-3.pdf#page=54)
  describes service 13 and the counted 53 response. The
  [ELM327 data sheet](https://www.elmelectronics.com/wp-content/uploads/2017/01/ELM327DS.pdf)
  describes protocol selection and KWP framing. Frames must match the
  expected addresses, length, checksum and response service.
- Ordinary reads send only the three fixed diagnostic queries. There are no
  actuator tests, coding, address sweeps or generic command entry.
  The CLI runs only the snapshot. The GUI resumes its existing engine session.
