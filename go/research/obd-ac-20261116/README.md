# Prado A/C compressor-status validation

Vehicle: Australian 2004 Prado 120, 4.0 V6, four-speed automatic, using the
existing 9600-baud KWP initialization and OBD-AUS BLE adapter. The user kept
the engine idling and confirmed each A/C change through the conversation.

The initial newer Toyota service-21 candidates, 21E6 and 2125, returned
NO DATA (service21-off.jsonl). They are not used by the production reader.

The older Toyota K-Line extension under service 01 responded:

| User-confirmed condition | 01EF reply | 01E8 reply |
| --- | --- | --- |
| A/C off, three observations | 41 EF 20 42 02 | 41 E8 50 00 01 |
| A/C on and cooling, eight observations | 41 EF 20 4A 02 | 41 E8 70 00 01 |
| A/C off again, three observations | 41 EF 20 42 02 | 41 E8 50 00 01 |

01E0 consistently returned 41 E0 91 12 05 F0, advertising PID EF. The
compressor magnetic-clutch control is bit 3 (mask 0x08) of payload byte B in
01EF, independently of the A/C request in bit 5 of byte A in 01E8.
Production polling uses 01EF only, after checking the EF capability bit.
The decoder requires the observed three-byte EF payload. It does not treat
NO DATA, an absent capability, a malformed reply or a stale reading as off.

The source mapping is an independent investigator's early Toyota K-Line
research: [original experiment](https://k183.bake-neko.net/densi/page16.html),
[their confirmed PID table](https://k183.bake-neko.net/densi/doc/exportedPIDs-A.csv).
That source covers another engine; the explicit off/on/off test above supplies
the evidence for using this mapping on this Prado. Toyota's
[Prado factory data list](https://toyotamanuals.gitlab.io/PZ471-Z00W0-CA/htmlweb/rm/rm1017e/m_05_0007.pdf)
identifies A/C MAG CLUTCH separately from A/C SIG. The modern candidate references
were [OBDb's original 4Runner signal definitions](https://github.com/OBDb/Toyota-4Runner/blob/main/signalsets/v3/default.json).

JSONL raw replies and timestamped wire exchanges are retained alongside this
note. The GUI and normal logger preserve each clutch observation's read time.
This is the ECU-reported clutch-control state, not independent proof that the
relay contacts or mechanical compressor operated. The separate status trace
uses steps; edge timing is limited by polling, and unknown intervals remain gaps.
Compressor polling is optional and shares a one-extra-request-per-cycle budget
with loop status and slower diagnostic fields. Its target interval is one
second; actual intervals can be longer. No actuator commands are sent.

A repeatable raw read is available through the existing logger:

```
bin/GasScope.app/Contents/MacOS/GasScope obd-trims --ble OBD-AUS \
  --probe-ac --count 3 --trace /tmp/ac-wire.jsonl
```

Probe mode emits undecoded 01E0/01EF/01E8 replies, not inferred compressor states.

The native build displayed the new optional compressor checkbox. The final
live GUI reconnect could not initialize the ECU because the user had switched
the car off (confirmed in the conversation); no further live UI check was
claimed. The earlier raw off/on/off captures completed while the engine was
running. Decoder, capability, unknown/stale-state, CSV and race checks passed;
the signed build passed all 59 frontend tests.
