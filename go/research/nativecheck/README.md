# Isolated native arithmetic and capability comparison

This research harness runs original AEB arithmetic functions under the bundled
Wine runtime. It does not launch the AEB UI or open a serial device. The EXE is
hash-checked, mapped as inert data and relocated manually; its entrypoint,
initializers and imports are never called. Only these routines execute:

- Reducer/gas interpolation `4f61f8`, `4f6454` and integer cast `ad711c`.
- Default-curve inverse `4f65c0`, for 641 quarter-degree inputs from −40 to
  120°C, followed by native forward conversion to check displayed readback.
- Battery callback `54f9d0`, with custom-scaling gate false.
- MAP callback `54ec88`, including its internal capability/parameter getters.
- Pure feature27 predicate via `4ffd10`, across16 first/second-word combinations.
  This executes the original jump table, not a transcription of its logic. It
  confirms the captured2480/0089 predicate is false and the Off/On gate passes.
  No injector-write routine is executed by this harness.

The interpolation check supplies derived ADC tables, not the original setup
routines. Thus it verifies interpolation/cast arithmetic separately from the
static evidence for curve selection and table generation.

From the repository root:

```sh
python3 go/research/extract_sensor_curves.py /path/to/__out_release_S.exe \
  --output /tmp/sensor_curves.json

cd go/research/nativecheck
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -o /tmp/aeb-nativecheck.exe .
cd ../../..
python3 go/research/nativecheck/run.py --checker /tmp/aeb-nativecheck.exe \
  --output /tmp/new-native-sensors.json
```

The runner uses the existing AEB Wine prefix and bundled helper. It refuses to
overwrite its output. It reads `go/internal/temperature/sensor_curves.json` and the EXE
at `C:\AEB2001N\__out_release_S.exe` within that prefix.

The generated fixture is checked in at
`go/internal/telemetry/testdata/native_sensors.json`. The main Go module's tests
compare all 7,168 results, covering every possible raw ADC byte. This is offline
native-function verification; it does not establish ECU compatibility or a
physical sensor measurement.

The additional fixture `go/internal/telemetry/testdata/native_injector_capabilities.json`
retains the16 predicate results. Go tests compare the support decision against
these original-function results. Static pointer/instruction evidence and captured
inputs are in `go/research/injector_control_evidence.json`. This corrected an
earlier jump-table indexing mistake; it is not actuator hardware validation.
