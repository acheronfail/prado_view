# Map K factor

The map workspace now shows AEB's “K mappa” setting as **Map K**. Edit offers the
same four nominal choices:1,1.5,2 and2.5. Review shows the actual setting change
before loading through the existing original backup, exclusive owner, fresh
baseline checks, acknowledgements and complete readback. Map cells and axes are
preserved; this is an independent ECU parameter, not a display-only zoom.

Custom bytes are displayed as Custom with their native engineering readback.
Keep custom is selected on entering the editor; no value is normalised unless
a technician explicitly chooses a standard setting. An unchanged standard choice
preserves the file bytes. Missing live188/flag evidence hides the editor; file
mode can still show the saved value. This increment uses the established ordinary
MODELLO_2568D profile. Other strategy/product profiles and physical validation
remain independent work.

## Native mapping

ComboKMappa declares `1`, `1.5`, `2`, `2.5`. Its full Enter handler488cb8 requires
Enter and a non-read-only control, reads the selected index and calls504c74.

| Choice | Stored scalar188 byte |
| --- | ---: |
|1 |128 |
|1.5 |85 |
|2 |64 |
|2.5 |51 |

The setter writes188 and updates cache2444. It does not edit K cells, axes,
149 levels, flags or manufacturer metadata. Prado View stages that same single
saved field `Sez0005.Prt0002` and preserves every sibling/metadata value.
The native complete-file load still supplies the established programming date.

Choice getter504c30 buckets raw values using thresholds51,64 and85; arbitrary
bytes can therefore appear as a standard selection in AEB. Exact standard bytes
are distinguished from custom values in Prado View to avoid silently replacing
custom calibration. Native engineering getter507eac enum188 returns128/raw,
with1 as the zero-byte fallback. Thus the nominal1.5 and2.5 choices have small
native quantisation differences. These are readback semantics, not proof of the
firmware's fuelling algorithm or a recommendation to change the setting.

`research/map_factor_evidence.py/.json` executes256 raw readbacks,1024 setters
(all starting bytes ×four choices) and48 complete Enter events across the three
ordinary flag contexts, both keys and read-only states. Original getter/setter/
engineering bodies execute; only the UI choice/read-only and transport boundaries
are intercepted. Complete object snapshots verify that only188's cache changes.
No entrypoint, OS, Wine, actual application or serial device executes.

`map_factor_capture_evidence.py/.json` checks fitted positive188 and3 reads,
including frame checksums, response status and lengths. Only hashes and metadata
are retained; private vehicle payloads stay excluded. This proves read support,
not write acceptance or physical engine effects.

## Validation and related operations

Go tests compare all native raw readbacks and choice mappings, stage standard
choices from representative standard/custom bytes, and assert exact siblings,
metadata and no-op preservation. Missing, short or stale188/flags block loading.
Simulated owner tests cover original custom backup/load/return, factor and
unrelated-setting races, scalar-write rejection and full-readback corruption.
HTTP tests cover strict input, inert staging, read evidence, comparison, load and
original return. The visual pass checks Keep custom, explicit replacement, named
review, direct comparison focus and a successful demo load with a backup.

Factory map reset and turbo adaptation can reset188 to128. Their comparisons now
name it Map K rather than leaving the field opaque. This does not alter their
native reset bundles. All pending physical checks share the consolidated list.
