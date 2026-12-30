# Injection strategy and turbo adaptation

Vehicle setup now provides a staged **Injection strategy** selector and **Turbo
adaptation** switch for the audited version0/default-temperature profile. Choices
are Sequential, Sequential MJ and Full group. A strategy change resets the factory
calibration for the current injector, including the full-group petrol axis when
applicable; review groups the map and axis values separately. Selecting the current
strategy does not reset anything. Turbo-only changes preserve the map.

Drafting never writes to the ECU. Loading uses the existing single serial owner,
automatic original backup, fresh applicability checks, acknowledgements,
finalisation/reconnect and complete readback. The verified action is recorded as
`change_strategy`. Native-code, simulated-owner and demo checks pass; physical
validation remains pending. These settings describe ECU adaptations, not automatic
identification of engine hardware. The retained fitted read is Sequential, turbo off.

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

## Editing scope and remaining work

Editing requires an audited strategy0/1/2, Flag1 based on9344 and Flag2 based on137
with only the verified strategy/turbo bits, zero Flag3/4, default gas-temperature
selection, module0, a twelve-by-twelve map and a known installed injector preset.
Supported engine counts are3/4/5/6/8. Connected editing additionally requires fresh
matching flag, protocol, sensor selector, count, hardware/software injector type,
manufacturer data, both axes and every stored map row. Missing data suppresses the
editor rather than substituting file defaults. Complete-loader compatibility does
not enable all older typed editors on these additional profiles.

Codes3/4 remain read-only as Other strategy. Other MAP/diagnosis/temperature,
module and product contexts require further evidence. Independent map editing on
the additional strategy profiles remains unavailable; the map can be inspected
and compared. Physical engine/injector compatibility and actual behaviour require
separate vehicle validation.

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

Prado View now admits the additional version0 complete read/backup profiles with
Flag1 based on9344 plus the full-group bit, Flag2 based on137 plus turbo/MJ bits,
Flag3 zero, Flag4 zero/grouped-MJ only, and the default temperature selector.
Invalid full-group+sequential-MJ combinations, conflicting grouped-MJ state,
unavailable/malformed flags, nondefault temperature selection, other MAP/diagnosis
contexts and extended protocol remain rejected in this new path. Existing
ordinary-profile support is retained. Version0 cannot query extended module371,
so its component path is the audited module0.

The audited read profiles can be inspected/exported without writing. The three
installed strategy choices now support the transaction above; grouped-MJ codes3/4
retain read/backup support only. Legacy changeover edits continue enforcing their
existing ordinary-profile restrictions.

The complete saved-file loader is deliberately distinct from selecting a strategy.
AEB loads the supplied map rather than rerunning the selector's factory reset.
Prado View therefore permits complete-file loading between the audited editable
profiles, with fresh source checks and the usual reviewed backup/verified restore.
This permits restoring the original custom-map backup after a strategy change.
Selecting Sequential again would instead create another factory-reset draft.
Explicit strategy-edit requests still require an exact recomputed reset target;
unrelated changes or omitted reset fields are rejected before writes.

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

The application embeds a generated copy of this verified model, with its source
hash. `research/export_strategy_model.py` reproduces it without native execution.
`check_strategy_cylinders.py` additionally checks16 native reset traces spanning
injector types22/42, counts3/5/6/8 and sequential/full-group branches; the original
core traces cover the remaining four-cylinder baseline. Engine count and injector
identity are preserved. `strategy_cylinders_evidence.json` retains trace and model
hashes.

Turbo's factory path resets native188 (`Sez0005.Prt0002`) to128 and clears the
manufacturer-configuration marker, preserving the map and all unrelated values.
When188 is available, it must match the source before loading. Native18 level
references are never changed by this workflow.

Config tests cover all30 injector choices and exact resets/no-ops; HTTP/demo tests
cover draft/review/load and returning the original custom map. Transport-owner
tests cover source races during backup, bad acknowledgements, unrelated readback
corruption and cancellation after the last write. The consolidated vehicle
checklist retains the remaining real-ECU validation.
