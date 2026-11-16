# OBD-AUS hardware validation, 2026-11-16

Vehicle: Australian 2004 Prado 120 4.0 V6, four-speed automatic. The user
confirmed ignition on for the first capture and engine running on petrol for
the idle capture. No phone app was connected.

The Mac discovered `OBD-AUS` advertising BLE service `FFF0`. Connection and
service discovery returned receive `FFF1` (read + notify, properties 18) and
transmit `FFF2` (write + write without response, properties 12). The transport
subscribes to FFF1 notifications and writes ELM ASCII commands with response
to FFF2. The adapter identifies as `ELM327 v1.5`.

The existing Prado sequence was accepted: ATZ, ATE0, ATL0, ATH0, ATM0,
ATIB96, ATIIA13, ATSH8213F0, ATTP4. PID 0100 responded after `BUS INIT: ...OK`
with `41 00 BF 9F A8 91`. No vehicle settings or fault memory were written.

- `engine-off-wire.jsonl`: three samples; RPM 0, both STFT 0, fuel-system status
  01/01 (open loop).
- `petrol-idle-wire.jsonl` and `petrol-idle.csv`: ten samples, RPM 722.5–743.75,
  fuel-system status 02/02 (closed loop), Bank 1 STFT −11.71875 to −7.8125%,
  Bank 2 STFT +7.8125 to +12.5%.

Requests 0103, 0106, 0108 and 010C are sequential. A sample's time is the
start of that cycle, not an engine-cycle synchronization point. The idle
capture took about 1.3–1.8 seconds per row including the 200 ms pacing delay.
BLE notifications split replies at arbitrary positions; the byte-stream
parser handles this and has a regression test with one-byte fragments.

This establishes read compatibility with the actual adapter and ECU. The
petrol idle capture alone cannot diagnose the bank difference or attribute it
to LPG. Warm matched petrol → LPG → petrol captures, long-term trims, and
stable LPG pressure are still needed for diagnosis. Automatic reconnect,
Windows/Linux BLE and long-term trim collection are not included in this pass.

References: [supplier's early-Prado sequence](https://obd2australia.com.au/2004-2006-toyota-prado-working-with-obd2/),
[ELM327 datasheet](https://www.elmelectronics.com/wp-content/uploads/2017/01/ELM327DS.pdf),
[Apple CoreBluetooth central operations](https://developer.apple.com/library/archive/documentation/NetworkingInternetWeb/Conceptual/CoreBluetooth_concepts/PerformingCommonCentralRoleTasks/PerformingCommonCentralRoleTasks.html).

## Desktop integration check

The rebuilt native app connected to OBD-AUS and the AEB USB adapter together.
Its live panel and short-term trim chart both displayed real readings. A short
combined recording was made, both transports disconnected, and the file
reopened through the native picker. The trim chart survived replay, including
negative values, and the app no longer showed live OBD values after disconnect.
`combined-lpg-obd.jsonl` retains that approximately 32-second capture (97 AEB
snapshots, each with its latest OBD sample and original OBD cycle timestamp).
The AEB fuel state changed from waiting to gas during the recording; there is
no settled petrol comparison interval in this file. While on gas the captured
trims were often around +15–20% Bank 1 and −20–21% Bank 2. This remains a short
functional capture, not a matched fuel comparison or a diagnosis.

## Polling-rate benchmark

With the adapter and ignition available, the following were measured from
actual ECU replies on 2026-11-16. Frame rate refers to a fresh pair of trims,
not the number of individual PID replies or repeated values in AEB snapshots.

| Mode | Typical cycle | Measured mean rate |
| --- | --- | --- |
| Original four PIDs + 200 ms pause | 1.35 s median | approximately 0.7 Hz |
| Four PIDs, no pause, learned one-response limit | 0.84 s median | approximately 1.2 Hz |
| Both trims every cycle, loop status roughly every 2 s, no OBD RPM | 0.420 s median | 2.075 Hz across 45 frames including startup |
| AEB combined recording above | 0.320 s median | approximately 3.1 Hz |

`rate-full.csv` / `rate-full-wire.jsonl` retain 30 full frames;
`rate-trims.csv` / `rate-trims-wire.jsonl` retain 45 trim-priority frames.
The latter trace contains no 010C RPM request. Typical consecutive trim-only
cycles reach 2.4 Hz, but periodic status polls reduce the sustained average.
This does not match the observed AEB sampling rate. Other loads/conditions may
change the rate; the desktop panel displays a moving measured rate.

The client first issues an unrestricted query for each PID. Only after parsing
exactly one valid reply does it append the ELM one-response digit on later
requests, avoiding the final wait for additional responses. It falls back if
the adapter rejects that syntax. Unknown/multiple replies remain errors.
See ELM327 datasheet pages 33 and 53 for response limits. Page 46 documents
multiple-PID requests as CAN-only; this vehicle uses protocol 4 (KWP), so this
implementation keeps separate standard PID requests. No Toyota-specific bulk
read has been established.

The native UI follow-up verified discovery of OBD-AUS in the Bluetooth
selector, connection via its UUID, approximately 2.1–2.2 samples/s in the live
panel, independent USB/OBD header states, and the red REC state during a short
recording. The header remained visible after scrolling down to the trim and
pressure plots. Stopping the recording and disconnecting each adapter updated
the corresponding indicator independently. Both transports were released at
the end of the check.
