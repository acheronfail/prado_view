# Prado View

Prado View records and charts LPG and engine data from a Toyota Land Cruiser Prado 120 on macOS, Windows and Linux.

![Prado View demo showing six injector traces as the engine switches from gas to petrol and back](docs/prado-view.png)

- Compare petrol and gas injection times for each injector channel.
- Track gas pressure, fuel trims, coolant temperature and vehicle speed.
- Mark events, replay recordings and export CSV or JSONL.

## Try it

Install Go 1.25+, Node.js 22.18+ with npm, Python 3, [just](https://just.systems/) and the [native build tools for your platform](docs/gui.md#build). From the repository root, run `just run` and select **Try the demo**. No adapters are needed.

## Connect your Prado

- **LPG** — Connect the AEB2001N gas ECU over USB. Add an OBD-AUS Bluetooth adapter for engine data on macOS or Windows. Recording starts when you connect.
- **Diagnostics** — Connect the OBD adapter for an [experimental airbag code read](docs/prado-srs.md).

Choose **← Connections** to switch tasks without disconnecting.

**ECU writes are experimental.** Check the [hardware validation notes](docs/hardware-validation.md) before changing settings.

[Desktop guide](docs/gui.md) · [CLI guide](docs/cli.md) · [Original AEB2001N macOS wrapper](aeb/README.md)
