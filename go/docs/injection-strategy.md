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

The read codec does not widen `ordinaryFlag1/ordinaryFlag2` or typed editing
permissions. The separately audited complete read/backup extension below admits
only its verified profiles. Actual strategy changes remain unavailable until the
full coupled edit/review/load workflow is implemented. Existing engine edits preserve
the strategy bits. Unknown combinations remain explicit rather than normalised.

## Remaining implementation

1. Resolve installed/product combo choices beyond the three DFM labels and their
   applicability, including the grouped Flag4 branch.
2. Broaden complete read/core/component profile coverage beyond the ten verified
   default-temperature9344/137 contexts where required; retain unknown fields and
   real unavailable replies.
3. Derive baseline-independent factory resets from the touched bindings, include
   the outer full-group55 reset, and investigate runtime-only turbo changes.
4. Stage the complete coupled edit, review resets, back up, load and verify full
   readback using the existing owner. Then perform supported vehicle validation.

## Verified complete reads and backup profiles

`audit_strategy_profiles.py` generates ten complete native core traces: the five
strategy indices with turbo off/on, on the9344/137 base profile. Every trace has
395 read descriptors,1784 file bindings and774 write layouts; descriptors and
bindings match the established core, and only3/192 flag values differ. Each input
and trace is hash-bound in `strategy_profile_evidence.json`.

`component_defaults.py --strategy-profile-audit` checks all553 module0 default
encode/decode entries in those same contexts, observing reads across all four flag
words. Entries match the established component evidence and no flag-word reads
occur. This holds DFM/runtime metadata and the default temperature curve fixed;
arbitrary firmware, custom metadata or other module profiles are not established.
`strategy_component_evidence.json` retains the profile/entry fingerprints.

GasScope now admits the additional version0 complete read/backup profiles with
Flag1 based on9344 plus the full-group bit, Flag2 based on137 plus turbo/MJ bits,
Flag3 zero, Flag4 zero/grouped-MJ only, and the default temperature selector.
Invalid full-group+sequential-MJ combinations, conflicting grouped-MJ state,
unavailable/malformed flags, nondefault temperature selection, other MAP/diagnosis
contexts and extended protocol remain rejected in this new path. Existing
ordinary-profile support is retained. Version0 cannot query extended module371,
so its component path is the audited module0.

The new profiles can be inspected/exported without any write. Configuration
editing/loading stays explicitly blocked until the coupled transaction is ready;
both the complete loader and legacy changeover route enforce that boundary.
Other runtime fuel/injector controls are separate. Tests bind the core/component
proof to the established layouts, round-trip all ten profiles, reject unproven
contexts, and exercise owner inspection/backup plus rejected write attempts.
The existing ordinary readers and editors continue to use their established
profile gates.

## Reset model across all installed injector choices

`trace_strategy_presets.py --injector-codes ... --strategies 0 --no-turbo`
now covers all30 installed injector IDs, with two independent synthetic starting
states each. The stronger second state perturbs every parameter-backed field
touched in the first trace, within its recovered integer bounds. Its native
pre-reset serialization must confirm every perturbation took effect. This avoids
mistaking an unchanged seed/default for a reset constant.

`build_strategy_presets.py` requires the exact same337 parameter-backed fields and
final values across both initial states for every injector. No strategy flag,
injector identity or host-only vehicle metadata is borrowed into that reset set.
It adds the separately established manufacturer-configuration clear and retains
the outer handler's twelve raw full-group55 axis values. All30 pairs pass, with
181 shared values after factoring common data. The research model is
`strategy_presets_model2568d.json`; `strategy_presets_matrix_evidence.json` binds
each synthetic input, factory resource and native trace to the model hash.

The model is deliberately not embedded or applied by the application yet. The
next increment must wire the complete staged edit, review and owner load path,
include the outer full-group axis overrides, verify engine/cylinder/profile
applicability and preserve unrelated data. Turbo's factory path additionally
touches native188 (`Sez0005.Prt0002`) and host metadata on the tested resource;
its semantics/applicability must stay explicit rather than being dropped because
its default value happened to be unchanged. The previous fourteen-trace evidence
remains the narrower outer/profile exploration, not the stronger337-field reset
proof.
