# First direct vehicle validation

2026-11-09, Australia/Adelaide. The independent Go client successfully read the
MODELLO_2568D/11.52 ECU, identification0038340b, using the USB serial adapter at
9600 baud with buffered frame echo. This session exercised reads and live charts;
Go injector substitution and fault clearing were not exercised.

## Retained evidence

Private captures are under ignored `captures/2026-11-09-direct/`:

- `engine-off-01.jsonl`:25 CLI snapshots, calibration and raw I/O trace.
- `gui/sessions/session-20261109-073918-1137729691.jsonl`:964 snapshots over
  317.04 seconds, including41 inactive,249 petrol,493 waiting and181 gas samples.
  Diagnosis and operating counters were polled; the recording stopped without
  error. No injector/diagnosis action records were created.
- `warm-gas-01.jsonl`:30 further Go snapshots after the official-app comparison,
  at679–731rpm, ending at73°C reducer temperature. Raw serial trace retained.
- `official-running/`:device-scoped Wine capture,7567 checksum-valid transactions,
  zero rejected envelopes, including4349 main packets. There were168 valid
  negative ECU replies; these are retained separately from framing failures.
- `official-transactions-final.jsonl`, petrol/gas screenshot matches and
  `validation-summary.json`:derived evidence. The native screenshots show both
  the official numerical Display and actual GasScope petrol/gas charts.

The user started the engine on petrol, used the usual brief throttle input to
permit gas changeover, selected petrol with the dashboard control, and later
selected gas using AEB's toggle. These are vehicle/operator actions, not Go
actuator commands. AEB's toggle caused captured command34 writes to vector3;
the first capability/control word changed2480→2c80→3c80→3480. The exact meaning
of those control bits has not yet been reimplemented. Do not copy whole flag
words into an actuator implementation or infer that all bits are immutable
capabilities. The fresh Go warm capture read flags80348900.

AEB exited normally. Its capture wrapper restored the prior COM1 mapping with
exit0. The final Go capture completed and released the port. The user confirmed
engine stopped/cable disconnected; adapter discovery subsequently returned[].

## Cross-check against the official display

Each displayed set below matched one checksum-valid captured packet1 response.
The decoder regression fixture `internal/telemetry/testdata/vehicle_display.json`
also verifies reducer/gas temperature and both lambda voltage displays:12 values
per case,24 displayed values total. Expectations came from screenshots, not
from the decoder under test.

| Display | Petrol case | Gas case |
| --- | ---: | ---: |
| RPM |710|711|
| Gas timing1/2,ms |0.00/0.00|3.20/3.65|
| Petrol timing1/2,ms |2.71/2.65|2.01/3.30|
| Gas pressure,bar |1.41|1.19|
| MAP,bar |0.29|0.32|
| Battery,V |13.3|12.9|
| Reducer/gas,°C |67/23|71/25|

Run `go test ./internal/telemetry -run VehicleReadings` for this independent
display fixture. `research/inspect-capture` uses the existing replay parser to
export transactions even when a Display-only capture lacks packet4/5 triplets:

```sh
go run ./research/inspect-capture SERIAL.jsonl GO_BASELINE.jsonl NEW_TRANSACTIONS.jsonl
```

The supplied Go baseline provides the established calibration context/timebase;
the helper does not independently establish those from a Display-only capture.

## Observations to investigate

The first matched idle comparison used17 readings per period, approximately
1076rpm on petrol versus1075rpm on gas, with mean MAP0.294 versus0.307bar.
Petrol commands on gas were8.1–11.5% shorter in display group1 and31.4–34.9%
longer in group2. The reducer was still warming; this is provisional evidence,
not a fully warm, load-controlled diagnosis. Full result is fuel-comparison-01.json.

The later warm Go gas capture also showed a group split:

| ECU display channel | Mean petrol command,ms | Mean gas command,ms |
| --- | ---: | ---: |
|1A|1.948|3.201|
|1B|2.020|3.201|
|1C|1.935|3.201|
|2A|3.219|3.564|
|2B|3.281|3.587|
|2C|3.242|3.576|

AEB displayed the same separation. Group1's reported gas pulses stayed between
3.20000 and3.20256ms. No cause, mixture direction or faulty cylinder is inferred
from these timings alone. Physical bank/cylinder wiring and independent fuel
trim/mixture evidence remain unestablished; AEB showed OBD readings unavailable.

## Remaining gates

The live read/chart path is now exercised on the vehicle. Hardware validation of
Go injector substitution/restoration and fault clearing, physical cylinder mapping,
and native Windows/Linux runtime checks remain open. No maintenance write was
sent by Go during this validation session.
