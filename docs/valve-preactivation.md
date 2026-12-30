# Valve preactivation

The Gas changeover card includes valve preactivation when fresh ECU capability
194 is available, exactly30 bytes long and byte16 has mask0x04. File-only staging
uses the stored flag; the live comparison and load independently require the
capability. No support is inferred from that stored flag or a default file.
The retained fitted capture has this flag set but does **not** advertise the
control. It will therefore have no editable valve-preactivation row.

## Native behaviour

The full `CheckElettrovalvoleClick` handler474898..47495b reads checkboxbf4,
then calls500058 with enum19. This sets or clears **Flag1 mask0x80**, transmitted
with Flag2 in vector3. Other flags, timings and calibrations survive unchanged.
The informational dialog follows the write, and its reply does not gate it.
Initialisation guard1190 suppresses all writes. There is no direct handler
finalisation; Prado View's complete restore owner handles the load transaction.

`research/valve_preactivation_evidence.py` executes this complete handler and
real flag setter in isolation across960 synthetic contexts, plus all256 values
of the model38 visibility byte in4530b0..453190. Widget/resource/dialog calls
are explicit modelled boundaries. All serial transport is intercepted. No native
application entrypoint, OS, real login or device call executes.

Disabling the bit falls outside the earlier fixed-bit profile. Rather than just
loosening that gate, `audit_valve_profiles.py` verifies complete native core
load/read/write across12 combinations of the three MAP modes, both sensitivity
states and both valve states. All395 read descriptors,1784 file bindings and774
write layouts agree; only vector3 flag values differ. Component conversion
checks cover24 contexts, adding both diagnosis states: all553 default
encode/decode entries agree and none reads the flag words. These tests hold
factory metadata, module0 and the ordinary strategy fixed. They do not authorize
other products, arbitrary metadata or vehicle operation. Existing stricter
injector-preset and strategy selectors retain their own restrictions.

## Editing and restore

The editor changes only Flag1 bit128 and clears the existing manufacturer-file
marker when a real change is staged. No-op staging preserves the original bytes.
The review names valve preactivation as On/Off, including a combined file load
that also changes MAP mode or sensitivity. Positive vector3 must match the source
flags, apart from volatile fuel-state bits; positive malformed capabilities fail
closed. A missing/clear capability rejects a change in either direction.

The existing serial owner saves an original backup before writing, then performs
fresh comparison and full readback. A capability disappearing after backup
prevents writes. Failed acknowledgement or corrupt untouched calibration makes
the serial stream unusable. The HTTP/demo test stages without writing, reviews,
loads, saves a backup and returns to the original configuration. The demo
explicitly advertises a simulated capability; it does not represent the fitted ECU.

## Reproduction

With the hash-matched installed EXE and isolated Python environment:

```sh
python research/valve_preactivation_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/valve-handler.json
python research/audit_valve_profiles.py /path/to/__out_release_S.exe \
  --baseline /path/to/synthetic-ordinary.ini --output-dir /tmp/valve-core
python research/component_defaults.py /path/to/__out_release_S.exe \
  research/autocal_defaults_evidence.json --valve-profile-audit \
  --output /tmp/valve-components.json
go test ./internal/config ./internal/acquisition ./internal/gui -run TestValve
```

On a supported ECU, physical validation must confirm the backup, a reviewed
reversible toggle and return to the original settings. The current fitted
capture does not qualify for that toggle test. Advanced injector heating241
remains separate research; this setting is not a direct solenoid test command.
