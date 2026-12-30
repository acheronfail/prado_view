# Sensor operating modes: recovered dependencies

This investigation resolves the native pressure/temperature mode flags and the
engine-temperature parameter arithmetic before adding their editors. It does not
claim UI parity or widen production profile/restore gates. OBD remains excluded.

## Pressure mode is a pair of choices

`ComboPressioneKeyPress`454a58 handles both meter type and measured-pressure
choices. On Enter, unless read-only, it calls native500058 for feature13 and14,
then refreshes the controls. These update Flag1 bits0x2000 and0x10 respectively:

| Meter type | Measured pressure | Flag1 &0x2010 |
| --- | --- | --- |
| Absolute | Absolute |0 |
| Absolute | Differential |0x2000 |
| Differential | Absolute |0x2010 |
| Differential | Differential |0x10 |

The handler writes the flag vector twice; it does not write calibration120.
`RadioMapInternoClick`454a30 uses sender.Tag!=0 to set feature12, Flag1 bit0x08.
The internal radio has Tag1; the external radio has Tag0. Its refresh has not been
executed in this proof. The guided pressure wizard454d0c remains a separate task.

Current Prado View's ordinary profile supports the three0/0x10/0x2000 modes used by
its MAP/preset workflows. The fourth0x2010 combination and input-source bit0x08
need their own layout/conversion/capability audit; finding a native handler is
not permission to extend those guards or infer which live reading is absolute.

## Temperature mode flags

Native checkbox handlers use500058 and getter4ffd10:

| AEB control | Handler | Feature | Flag2 mask |
| --- | --- | --- | --- |
| Enable changeover with reducer temperature |45ac58 |8 |1 |
| Enable changeover with gas temperature |45ac88 |9 |2 |
| Use vehicle engine-temperature sensor |45ad58 |10 |4 |

The reducer handler only updates flags. Its form-loading guard1190 suppresses
writes. Gas and engine handlers also call4fd5ac after changing mode, then refresh
related controls. That follow-up helper contains a transport operation0x12 and a
20-second wait-helper argument; its transport, reconnect semantics and full UI
orchestration remain separate from the isolated setter audit.

Crucially,500058 has compound conversion bodies for features9 and10. It updates
flags, reads engineering values, installs the selected table and re-encodes
multiple stored parameters. A plain checkbox/flag write would omit those effects.
All eight low-bit combinations are representable in the original core file/read/
write layout; this does not prove physical sensor wiring or firmware support.

## Complete setter effects

`audit_temperature_source_changes.py` executes32 source migrations: each of the
eight initial low-bit states, both requested states and both compound features.
The synthetic baseline uses the known default sensor data and module0/2560
context. Transport is intercepted. Standard reducer/legacy gas table installation
and known component dispatch retain their explicitly documented research models;
the custom engine-table installation branch executes original504740 code.

| Source change | Core writes per invocation, including unchanged values |
| --- | --- |
| Gas-temperature changeover |3×1,53×1,117×1,81×4,92×10,47×9 =26 |
| Engine-temperature input |3×1,53×1,15×1,195×1,144×1,102×1,81×4,42×10,158×9,231×4,104×2 =35 |

These are native call counts, not proposed host write plans. Re-selecting the
current state still invokes conversion; it is not automatically a byte no-op.
The host must preserve unchanged data unless an actual mode migration is staged.
The original complete backup is the undo, rather than applying the opposite mode.

The engine path emits nine **unsigned** axis-shaped writes to legacy158, while
none of the twelve serialized signed bank-correction fields changes. This is the
same alias distinction found during gas-sensor migration. Replaying those requests
as bank correction edits would be incorrect. A file-backed implementation must
retain the actual serialized mappings and independently establish any component
or transport dependency. See `sensor_change_audit.json` for the earlier finding.

`temperature_sources_capture_evidence.json` verifies the framing, checksums,
status and sizes of15 retained fitted reads, excluding private payloads. Basic
source-change dependencies3/117/81/92/47 and the custom calibration138/139 are
positive. Engine-path dependency102 is canonically unavailable (CA/10), despite
138/139 being present. Those two readable records alone do not establish support
for enabling engine-temperature mode. Fresh applicability gates remain required.

## Engine-temperature calibration arithmetic

The native parameter Exit handler45a9d8 edits record138 through503784/503774.
It only writes in the form's parameter-edit state1890. Record138 has five signed
byte file fields; the native cache setter itself accepts an integer without a
signed-byte range clamp. Record139 contains30 unsigned ADC entries.

| Numeric input | DFM range | Stored parameter effect |
| --- | --- | --- |
| Pull-up resistance |1..5000Ω |138/0 = value/256;138/1 = value%256 |
| Temperature step |1..100°C |138/2 |
| Minimum temperature |−40..120°C |138/3 |
| Maximum temperature |0..180°C |138/4 = min(30, trunc((maximum−minimum)/step)) |

When maximum<=minimum, the native body first requests maximum=minimum+step.
Readback reconstructs pull-up as ((p0&255)<<8)|(p1&255), and computes the upper
extent as minimum+count×step. For the default4700Ω/5°C/−20°C/count30, the computed
extent is130°C. The last stored ADC point and the upper extent must not be
silently treated as the same index. Exact row-heading/edit codecs are pending.

`numeric parameter bodies` in the proof means original arithmetic and cache/
transport setters with explicit numeric getter/assignment models; it does not
claim that a full VCL widget or its paint/focus behaviour executes. The five-byte
cache/wire distinction needs care: a low resistance byte>=128 can exist as a
positive cache integer after editing, while a signed-byte ECU read has a negative
representation. Do not discard custom values or claim saved-file normalization
without tracing that serialization/readback boundary.

The retained proof covers64 pressure Enter/read-only/key events,8 MAP-source
radio events,32 reducer-temperature/loading-guard events and5,442 numeric
parameter bodies, plus two maximum<=minimum normalization cases. The Change
Parameters action and temperature-grid editor remain coupled follow-up work.

## Compatibility and next implementation

`temperature_mode_profile_evidence.json` proves24 native core contexts: all eight
temperature states under three existing MAP modes. Each retains395 read descriptors,
1,784 file bindings and774 write calls, with only the flag-vector values differing.
`temperature_mode_component_evidence.json` verifies553 identical component default
encode/decode entries across those24 contexts and observes no flag-word reads.
These proofs hold the supplied metadata/default temperature curve fixed; they do
not establish arbitrary custom curves or enable every other product profile.

Gas-temperature changeover now uses the compound workflow below. Engine input
applicability102, the legacy158 alias, custom-grid codecs and the fourth pressure
combination/source selection remain pending. New feature work is paused.

## Reproduce

```sh
/tmp/aeb-schema-venv/bin/python go/research/audit_temperature_mode_profiles.py \
  /path/to/__out_release_S.exe --output-dir /tmp/new-temperature-profiles \
  --output /tmp/temperature-profile-evidence.json
/tmp/aeb-schema-venv/bin/python go/research/component_defaults.py \
  /path/to/__out_release_S.exe go/research/autocal_defaults_evidence.json \
  --temperature-profile-audit --output /tmp/temperature-components.json
/tmp/aeb-schema-venv/bin/python go/research/audit_temperature_source_changes.py \
  /path/to/__out_release_S.exe --profiles /tmp/new-temperature-profiles \
  --output-dir /tmp/new-source-transitions --output /tmp/source-transitions.json
/tmp/aeb-schema-venv/bin/python go/research/sensor_mode_controls_evidence.py \
  /path/to/__out_release_S.exe --output /tmp/sensor-controls.json
python3 go/research/temperature_sources_capture_evidence.py \
  /path/to/verified-transactions.jsonl --output /tmp/source-read-evidence.json
```

The tools execute isolated hash-checked code with whitelisted or modeled external
calls. No Wine, program entrypoint, actual GUI, OS or vehicle transport executes.

## Gas-changeover implementation checkpoint

The Go conversion planner matches42 complete native transitions across all21
known sensor pairs. Actual mode changes reproduce serialized ADC re-encoding;
unchanged requests preserve raw bytes. `gas_changeover_profile_evidence.json`
extends the core audit to768 ordinary contexts with matching descriptors,
bindings and layouts. Only gas criterion bit2 is added to the existing ordinary
profile acceptance; engine/source extensions remain excluded.

Configuration → Setup → Gas changeover → Edit exposes **Require gas temperature**
and the conditional −40..120°C threshold, including the actual quantized value.
The threshold uses the selected reducer curve, matching native117 semantics.
Mode changes re-encode117/81/92/47 together. Positive complete matching flag,
selector, timer and dependent raw reads are mandatory before live review/load;
unavailable dependencies cannot be skipped. The existing whole-configuration
loader owns backup, ordered writes, finalisation and readback. Original backup
files can be restored without forcing another quantization pass.

Tests cover native transitions, no-ops, threshold limits, missing/short/extra/stale
evidence, staged HTTP review, full load and original return, backup failure,
bad acknowledgements and readback mismatch. Physical validation remains on the
vehicle checklist; simulated agreement does not establish sensor accuracy.
