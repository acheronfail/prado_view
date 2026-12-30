# Prado View

Prado View logs LPG and engine data and reads fault codes from a Toyota Land Cruiser Prado 120.

![Prado View showing petrol and gas injection times with simulated adapter readings](docs/prado-view.png)

- Compare petrol and gas injection times for each injector channel.
- Track gas pressure, fuel trims, coolant temperature and vehicle speed.
- Mark events, replay recordings and export CSV or JSONL.

## Run from source

On macOS, Windows or Linux, install Go 1.25+, Node.js 22.18+ with npm, Python 3, [just](https://just.systems/) and the [native build tools for your platform](docs/gui.md#build). From the repository root, run `just run`.

## Connect your Prado

- **LPG** — Connect the AEB2001N gas ECU over USB. Add an OBD-AUS Bluetooth adapter for engine data on macOS or Windows. Recording starts when you connect.
- **Diagnostics** — Connect OBD-AUS on macOS or Windows to [inspect sensors and fault codes](docs/prado-obd.md). Other ECU and [airbag reads](docs/prado-srs.md) are experimental.

Switch between **LPG** and **Diagnostics** without disconnecting. Choose **Stop recording**, then **Export recording** to save a copy while staying connected.

**ECU writes are experimental.** Check the [hardware validation notes](docs/hardware-validation.md) before changing settings.

[Desktop guide](docs/gui.md) · [CLI guide](docs/cli.md) · [Original AEB2001N macOS wrapper](aeb/README.md)
