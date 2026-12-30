# Petrol injection filter

Prado View has a staged filter editor under Configuration → Corrections. It shows
native matrix/time/shared RPM axes, with release/time-limit values in a second
disclosure. Select a matrix cell and enter its value in the single selected-value
input. Time headings are editable beside the map; RPM headings remain shared with
the K map and are read-only here. Review/Cancel and the selected-value input stay
visible while scrolling the editor. Saved comparisons have Before/After views.

Review stages a complete file without ECU I/O. The existing owner performs fresh
comparison, durable original backup, a second preflight, native bulk restore and
complete verified readback. Missing filter evidence blocks the requested restore
rather than silently omitting filter differences. Seven152 timer siblings and all
unselected cells/axes/other configuration fields remain exact. No independent
filter transport or finalisation sequence is introduced.

## Recovered records and display scale

| AEB control | Saved fields | Native read | Display |
| --- | --- | --- | --- |
| `DrawGridFiltro` | `Sez0003.Prt0000{row}_{column}` | 113, twelve 12-byte rows | raw byte /5 |
| Row headings | `Sez0003.Prt0001{index}` | 114, twelve words | raw /1000 ms |
| Column headings | `RiferimentiGiriK.RifGiriK{index}` | 61, twelve words | RPM; shared with K map |
| `DrawGridSgancio` | `Sez0003.Prt0002{index}` | 115, twelve bytes | integer identity |
| `EditTInjSup22` | `TInjFiltro.TInjFiltro6` | 152, word6 of8 | raw ×0.00256 ms, numeric-widget precision0.02 ms |

The matrix and release values deliberately have no physical unit. The helpers
establish their numerical scale, not percentage or injection-time semantics.
No live-cell highlight is inferred from the K map's operating-cell algorithm.
The viewer accepts stored raw values outside the ordinary input ranges without
clamping or rewriting them.

The reader is limited to the existing audited ordinary MODELLO_2568D profile and
12×12 dimensions. Live projection requires matching positive replies for every
displayed matrix/axis/release value, timer152/6, flags3 and clock121=2560. Missing,
short or changed evidence omits the panel. Nil read evidence explicitly means a
saved file. This is not a claim of newly measured ECU availability. Synthetic
demo records are explicitly supplied rather than mistaken for file fallbacks.

## Native execution evidence

`research/injection_filter_evidence.py` checks the installed executable hash and
executes isolated native numeric routines with transport intercepted. It verifies
all144 matrix coordinates, all256 byte values at three coordinates (768 writes),
3001 time-axis requests,256 release values and1500 full maximum-time Enter paths.
The real numeric-widget rounding assignment is checked separately. A non-Enter
key is inert; the maximum-time handler preserves all seven timer-vector siblings.
No executable entrypoint, imports, OS, serial transport or Wine startup executes.

Routine addresses/fingerprints are retained in `injection_filter_evidence.json`:
matrix501db4/501e24, axis501edc/501f24, release501fa8/501ff0 and maximum
handler475708. Matrix/release dialog selection and bulk editing are not executed
by this proof. The role-visibility slice438d83..438dfa runs with an explicit
model of AEB's role predicate: release and maximum controls follow that predicate.
This does not establish a firmware capability or execute real authentication.
The whole filter-tab product/role gate still needs a separate complete audit.
Read-only display does not grant access to writes based on these visibility states.

The time-axis setter truncates the binary floating-point product `ms*1000`.
For example1.001 ms stores1000, not1001. A future editor must preview the stored
result, retain unchanged raw words and check strict neighbour ordering after
quantisation. The axis dialog473cf4 checks neighbours across12 indices. Matrix
setter quantisation is0.2, with byte saturation; release setter truncates to a
byte. The maximum input is0.02..30 ms in0.02 steps and updates only152/6.
The staged editor enforces these bounds and final stored neighbour ordering;
complete-file backup restoration retains custom raw values outside widget ranges.

## Retained vehicle evidence and offline checks

`injection_filter_capture_evidence.py` checks all12 row113 reads and the six
related vector/scalar reads in the retained official capture. Request/reply
framing, checksums and payload sizes are verified; only payload hashes are
published. The fitted timer clock is2560. Positive reads do not prove write
acceptance or physical filtering behaviour.

Go tests check the native conversion tables, row/column mapping, matching file
and live projections, and rejection of unavailable, malformed and stale evidence.
The editor has been visually checked against explicit synthetic demo data.
Go and JavaScript previews match the retained full native numeric input domains.
Tests cover exact no-ops (including raw1001), sibling preservation, invalid/null
JSON, timing collisions after storage, named review and backup/load/return.
Simulated acquisition tests reject clock/untouched-cell races after backup, bad
acknowledgements and corrupted final readback. Native app-role predicates are
not firmware capabilities: the separate disclosure organises advanced settings;
it does not claim to reproduce AEB login or product routing. That wider routing
investigation and physical vehicle behaviour remain pending.

```sh
python3 go/research/injection_filter_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/injection-filter-evidence.json
python3 go/research/injection_filter_capture_evidence.py /path/to/transactions.jsonl \
  --output /tmp/injection-filter-capture-evidence.json
```

Unicorn/Capstone are required for isolated native execution; the capture checker
uses Python's standard library. Vehicle display comparison remains pending.
