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
   Choose **Diagnostics**. Both adapters stay connected.
3. Choose **Read SRS once**. Engine polling pauses for the snapshot and resumes
   automatically. LPG logging continues. **Cancel read** or **← Connections** cancels a pending read
   and returns to adapter selection.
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

## Compare seat positions or seatbelt states with OBD-AUS

[Toyota NCF233E, BE-74](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/ncf/ncf233e/m_be_0071.pdf#page=4)
describes a two-state seat rail sensor. We have no verified live seat data
identifier for this ECU. This experiment compares the same three diagnostic
requests already used by the snapshot reader.

1. With the car parked, ignition on, engine off and jumper removed, open
   **Diagnostics → Compare seat positions**. Keep the buckle state unchanged.
2. Move the driver's seat fully forward, let it stop and capture. Repeat
   fully rearward, then fully forward again. Keep clear of the seat rails.
3. Expand **Raw frames** and use **Copy frames** before leaving the screen.
   The comparison itself stays in memory. There is no need to clear codes
   or disconnect anything.

For an independent comparison, choose **Diagnostics → Compare seatbelt states**.
Stay parked with the driver’s seat fixed. Capture the driver’s belt unbuckled,
then buckled, then unbuckled again. Copy the frames before exiting. This uses
the same read-only requests and does not require clearing any codes.

For 21E1 and 21E2, a mask marks bits that flipped on the second reading
and returned on the third reading. Bytes are numbered from one
after the identifier. Framing and checksums are excluded. Service 13 is
compared separately as fault information. Repeat any apparent pattern to
check reproducibility. A change could reflect an intermittent fault.
Identical data cannot establish whether the sensor is working.

## Compare readings after a clear request

Clearing may erase **all SRS fault history** and cannot repair a fault.
Keep any evidence needed for diagnosis before clearing. This request has
only been tested with simulated replies. The Prado may reject it.

1. Park with the ignition on, engine off and diagnostic jumper removed.
   Keep the vehicle stationary throughout. Choose **Read SRS once**.
2. With a complete, unambiguous read containing a candidate code, the GUI
   saves the original report as `sessions/srs-*.json` in its data directory.
   Choose **Clear SRS codes…** only if you intend to erase the history.
3. Type `CLEAR SRS` and choose **Clear all SRS codes**. The confirmation
   applies once to the latest snapshot on this connection for five minutes.
   Prado View checks speed and RPM directly, then repeats the SRS reads.
   Missing data, movement, a running engine or changed replies block the request.
4. After polling resumes, choose **Read SRS once** to compare the raw replies.
   The comparison stays in the app for that adapter until dismissed, replaced
   or the app closes. An acknowledgement does not establish that a code was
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
