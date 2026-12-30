# Prado 120 SRS snapshot

This experimental mode makes one read-only attempt through the OBD-AUS
Bluetooth adapter. It has been tested against synthetic replies only. A 2004
Australian V6 Prado engine session is confirmed, but SRS communication,
the diagnostic address and response layout still need vehicle confirmation.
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

## What the snapshot means

- An initialization failure or NO DATA is inconclusive. The ECU may require
  different timing or a different interface. A negative response means
  the controller declined that request. Neither means the SRS passed.
- The two Toyota identifiers are candidates for current and past fault
  information. Their data stays raw until the Prado layout is verified.
- Only a matching, counted 53 reply with complete two-byte pairs is shown
  as possible J2012 codes. Other layouts stay raw. The reader has no
  confirmed seat position live data or current versus historical decoding.
- [Toyota RM990E, 05-1251 to 05-1260](https://www.jdmfsm.info/Auto/Japan/Toyota/Land%20Cruiser/J120%20Land%20Cruiser%20Prado%20%282002-2009%29/2002-2009%20Land%20Cruiser%20Prado%20RZJ120%20RZJ125%20TRJ120%20TRJ125%20GRJ120%20GRJ125%20Service%20Manual%20General%20%28PZ471-Z00W0-CA%29/htmlweb/rm/rm990e/m_05_1251.pdf)
  associates B1153 / 25 with the driver's seat position sensor circuit.
  This code alone cannot distinguish a sensor fault from damaged wiring.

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
- Only the three fixed diagnostic reads are requested. No clearing,
  actuator tests, coding, address sweep or generic command entry is provided.
  No engine polling or auto-recording starts in this mode.
