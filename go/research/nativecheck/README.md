# Isolated native arithmetic comparison

This research harness runs original AEB arithmetic functions under the bundled
Wine runtime. It does not launch the AEB UI or open a serial device. The EXE is
hash-checked, mapped as inert data and relocated manually; its entrypoint,
initializers and imports are never called. Only these routines execute:

- Reducer/gas interpolation `4f61f8`, `4f6454` and integer cast `ad711c`.
- Battery callback `54f9d0`, with custom-scaling gate false.
- MAP callback `54ec88`, including its internal capability/parameter getters.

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
overwrite its output. It reads the checked-in sensor_curves.json and the EXE
at `C:\AEB2001N\__out_release_S.exe` within that prefix.

The generated fixture is checked in at
`go/internal/telemetry/testdata/native_sensors.json`. The main Go module's tests
compare all 7,168 results, covering every possible raw ADC byte. This is offline
native-function verification; it does not establish ECU compatibility or a
physical sensor measurement.
