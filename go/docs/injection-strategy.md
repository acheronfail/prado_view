# Injection strategy and turbo adaptation

Vehicle setup displays the stored **Injection strategy** and **Turbo adaptation**.
They are read-only in this increment. Both values require complete, matching
positive3 and192 replies on a connected ECU; missing192 does not turn saved
Flag3/4 defaults into measured sequential operation. File-only views use the
stored flags. These are ECU adaptations, not automatic identification of engine
hardware. The retained fitted read has sequential operation and turbo adaptation
off. Strategy/preset editing and vehicle validation remain unfinished.

## Native flags and readback

The complete strategy handler is `ComboFullGroupKeyPress`45b89c. Enter, editable
state, changed selection and an accepted confirmation are required. A rejected
dialog returns the previous selection without writes or a factory reset.

| Native setting | Setter/getter enum | Saved flag | Mask | Read vector |
| --- | --- | --- | ---: | ---: |
| Full group |500058/4ffd10 enum18|Flag1|0x0040|3|
| Sequential MJ |500058/4ffd10 enum24|Flag2|0x4000|3|
| Grouped MJ branch |500f08/500cb0 enum22|Flag4|0x0040|192|
| Turbo adaptation |500058/4ffd10 enum16|Flag2|0x0020|3|

The earlier note describing strategy changes as Flag2/Flag3 changes was incomplete:
full group is Flag1 and the extra grouped branch is Flag4. Equal bit positions in
other flag words are unrelated. Native display43bc54..43be1e gives the following
indices. Installed DFM labels establish names only for0/1/2; the UI uses **Other
strategy** for3/4 until installed-list/product labels are resolved.

| Full-group bit | Sequential-MJ bit | Grouped-MJ bit | AEB index |
| ---: | ---: | ---: | ---: |
|0|0|0|0: Sequential|
|0|1|0|1: Sequential MJ|
|1|0|0|2: Full group|
|0|0|1|3|
|1|0|1|4|
|Any other combination|||−1: unrecognised|

`research/injection_strategy_evidence.py/.json` executes the complete strategy
and turbo handlers, native flag helpers and display branch.60 strategy routes
cover three initial Flag2 values, two neighbouring Flag3 values, five selections
and both dialog outcomes. All eight read combinations, four turbo routes and
Enter/unchanged/read-only guards are checked. UI, resource selection and
configuration/finalisation boundaries are explicitly intercepted. All transport
is intercepted; no application/OS/serial operation executes.

## Coupled reset requirements

An accepted strategy change clears/sets the three flag bits together, preserving
all other words, then invokes native configuration mode9 with **mask2** and custom
arguments including the current injector type and fuel. On full-group branches2/4,
it additionally applies native501cdc to every petrol-time axis entry, using the
b5f618 constants, then finalises. On the synthetic12-row/timebase2560 case these
are twelve indexed scalar55 word writes. These actions belong to one reviewed
preset change, rather than an independent flag toggle.

Turbo's48a328 handler has its own confirmation, Flag2 mutation and mode9 factory
load with **mask0x80**. Rejected confirmation restores its checkbox without writes.
The previous injector selector's **mask0x40** path is different from both.

`trace_native_restore.py --factory-mask 2|0x40|0x80` now traces these independently
established masks. A non-injector mask cannot be combined with `--injector-code`.
The map database/INI/transport boundaries remain modelled from extracted native
resources. `trace_strategy_presets.py` reproduces14 native core traces: five
strategy branches and two turbo states, each with factory and perturbed synthetic
baselines. The installed DLL resource selector is guarded and executes with no
calls/imports; the chosen LPG/type42 resource is259 in these cases. Inputs,
resources, traces and harness are hash-bound in `strategy_presets_evidence.json`.
This is a research matrix, not a production preset table.

The strategy mask changes145 parameter-backed fields on the factory baseline and
157 on the perturbed one, predominantly map/axis values. This is a before/after
count, not the number of fields reset. Turbo mask0x80 produces no additional
changed parameter-backed file values on these installed resource/type42 cases;
it still touches runtime state. This does **not** prove that turbo is flag-only
on other products or that runtime effects are absent. The outer handler's flag
change and full-group axis reset are separately evidenced, not silently included
in the factory-core trace.

The read codec does not widen `ordinaryFlag1/ordinaryFlag2`, native read schemas,
component conversions, injector preset compatibility or complete restore
permissions. Actual strategy changes remain unavailable until the full coupled
presets and affected readback profiles are verified. Existing engine edits preserve
the strategy bits. Unknown combinations remain explicit rather than normalised.

## Remaining implementation

1. Resolve installed/product combo choices beyond the three DFM labels and their
   applicability, including the grouped Flag4 branch.
2. Verify complete native read/core/component layouts for changed strategy/turbo
   profiles; preserve unknown fields and real unavailable replies.
3. Derive baseline-independent factory resets from the touched bindings, include
   the outer full-group55 reset, and investigate runtime-only turbo changes.
4. Stage the complete coupled edit, review resets, back up, load and verify full
   readback using the existing owner. Then perform supported vehicle validation.
