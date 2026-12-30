# Correction map

Prado View now displays, compares and stages edits to the ordinary MODELLO_2568D correction map
under Configuration → Calibration map → Correction map. This is a snapshot:
Read ECU refreshes it. Its values are distinct from K coefficients, bank
correction158, manual correction149, advanced-calibration differences216 and
petrol contribution208. OBD remains outside scope.

## Native display evidence

The primary `DrawGridAdatta` declares seven columns and thirteen rows including
headers, so the visible data is12×6. `RadioAdatta` is captioned “Mappa correzioni”.
`DrawGridAdattaDrawCell` at48b670 uses getter50272c and signed integer formatter
44d0d0 with the literal `%i`. No percentage suffix or timing unit applies to the
stored correction values. Their physical fuelling effect is not established here.

The schema independently maps all72 cells to signed bytes in record235, twelve
row-vector reads of six bytes each, saved as `Sez0005.Prt0003{row}_{column}`.
The RPM headings use record61 indices2c and2c+1, adding then shifting right once;
odd sums round down. Time headings use the shared55 axis and native501c64
conversion with timer121=2560: raw×0.00256ms, displayed to two decimal places.

`research/correction_map_evidence.py` executes the original getter across every
signed byte at every displayed coordinate (18,432 cases),18 native paired RPM
heading calculations and12 original timing conversions. It checks the DFM,
schema, signed format and call sites and fingerprints the native routines. The
hash-checked EXE executes only isolated slices with synthetic caches; no program
entrypoint, OS, Wine, UI or serial device runs. Painting/string conversion is
inspected rather than emulated. The proof does not establish editing, access
rules, firmware interpolation or operating-cell selection.

`research/correction_map_capture_evidence.py` independently validates retained
fitted reads for all twelve235 rows and the shared3/55/61/121 records, including
framing, success status, lengths and checksums. Its report retains only hashes
and framing metadata, excluding private vehicle payloads. This proves read
support, not write acceptance.

## Host behaviour and limits

Saved-file inspection requires valid signed values, a supported ordinary12×12
axis profile and increasing shared axes. Live projection additionally requires
all twelve matching235 rows, complete matching55/61 axes, matching flags3 and
positive timer121=2560. Missing, short, oversized or stale reads hide this view;
exporter defaults never establish live support. The independent K view remains
available if the correction view is unavailable.

The table uses cool/warm shading for negative/positive values and explicit signs.
Saved-file/ECU comparisons offer Before/After and, when axes match, Changes.
Different axes suppress subtraction. The comparison list groups these cells in
numeric row/column order. Assignments use the existing reviewed complete-file backup/load workflow.
Nothing writes while selecting cells or applying a local adjustment.

## Staged selection edits

The editor now supports rectangular drag/Shift-click selection, Select all, Set,
Add and Change by %. Apply to selection updates the local preview; Review changes
stages only final changed cells. Cancel discards the draft. Sequential operations
act on the current preview, including saturation; the opposite adjustment is not
an undo. Existing custom values remain exact until explicitly included in an
operation. An unchanged custom-value assignment preserves the original file bytes.

`research/correction_map_edit_evidence.py` executes19,968 original arithmetic
bodies,144 complete native selection events and513 setter boundary inputs, plus
cancel, NACK and disconnected-cache checks. The real native substring predicate
runs over synthetic internal application-role identifiers; UI/string primitives
and transport are intercepted. The10-character integer input and three operation
labels are checked against the original dialog. Standard-role frontend results
match every retained native case; the Go endpoint independently checks final
assignments, coordinates and the native−50..50 standard-role result domain.

The native handler47f184 computes set/add/percentage BEFORE limiting results.
Add wraps as a signed32-bit integer. Percentage uses double precision, truncates
toward zero through ad711c, then uses the low signed32 bits. The standard access
role clamps results to−50..50. Two other internal roles omit that clamp; setter
50274c then limits−127..128. The128 cache value transmits0x80, which reads back
as−128. Wider application-role editing remains pending; it is not exposed as a
speculative “expert” control. No firmware fuelling interpretation is inferred.

Every native setter marks host dirty37e0 and clears manufacturer bit128 in53/0
when present, including its separate metadata transaction. Staged changed files
therefore set Generale.Ufficiale=0; other metadata and all unrelated values remain
unchanged. The standard-role editor submits explicit final assignments through
`POST /api/configuration/correction-map`, separate from the eventual ECU load.

Whole-file restoration rechecks all matching235 rows, shared axes, flags and
clock immediately before programming. A requested correction edit cannot be
silently skipped as “unavailable” while other changes load. Backup restoration
accepts the original full signed-byte domain, independently of editor result
limits and display-only axis ordering; original custom calibration stays exactly
restorable. Strategy-bundle compatibility retains its existing separate audit.

Owner tests verify backup-before-write, exact target readback and return to the
original custom map, backup failure, changes after backup to unedited cells/axes/
clock, bad acknowledgements and corrupted final readback. HTTP/demo tests verify
that drafts perform no ECU action and the reviewed load/backup return works.
Physical write acceptance remains unvalidated and is on the vehicle checklist.

The separate contribution grid uses208 with a legacy205 source alias and a
persisted enable flag. The fitted capture returned canonical unavailable for208
and216. They remain pending research, rather than exposed using file defaults or
classified unsupported across every ECU.

## Reproduce

```sh
/tmp/aeb-schema-venv/bin/python go/research/correction_map_evidence.py \
  /path/to/__out_release_S.exe --output /tmp/correction-map-evidence.json
python3 go/research/correction_map_capture_evidence.py \
  /path/to/verified-transactions.jsonl --output /tmp/correction-map-capture.json
```

Offline tests cover native display parity, actual exporter signed decoding of
all256 bytes, complete axes/profile/row evidence, saved-file inspection and GUI
projection. Physical display agreement remains on the consolidated vehicle list.
