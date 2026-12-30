# Manual calibration corrections: native effects

Prado View provides the ordinary12×12 coupled editor under Calibration map →
Adjust by load. Four load rows have Idle / Off idle levels, with separate −5 all
and +5 all actions. Every action stages a complete candidate file and opens the
existing comparison; it does not immediately write the ECU. Vehicle validation
remains pending.

## The eight controls are load adjustments, not cylinders

The installed `PanelCarburazione` declares four rows and two columns:

| Native row | Idle tag /149 column | Off-idle tag /149 column |
| --- | --- | --- |
| Very low load |0 /0 |1 /1 |
| Low load |2 /0 |3 /1 |
| Medium load |4 /0 |5 /1 |
| Maximum power |6 /0 |7 /1 |

The row index is integer `tag/2`; the column is `tag%2`. Published primary-form
field offsets are checked against these names independently of DFM tags. All
inputs declare whole levels−50..50. No percentage unit is established: the
operation adds K points directly. These controls are not bank/injector selectors.
Other149 columns remain opaque stored siblings, not additional exposed regions.

## A numeric Enter updates both149 and the K map

The complete44d47c event reads the current signed149 level using502544, subtracts
it from the requested level, and passes that delta to5025ec. The helper walks the
native map-region table atb8f794, changes matching K cells through501a18, then
updates the signed149 level through502560. The latter saturates to−128..127,
which is the raw storage range, not the text input range.

For each selected K cell, a result outside0..255 is **skipped**, not clamped. Its
old value stays exact. The149 level still changes even when some map cells are
skipped. Unselected K cells, other correction slots, both ordinary flag words
and all unrelated data remain unchanged in the audited events. Manufacturer
metadata follows the existing native update. Native zero-delta Enter still
reasserts matching cells and the unchanged level; a staged no-op need not send
that redundant traffic.

The static region table contains13 rows ×12 columns. Rows0..2,3..5,6..8 and9..12
belong to the four load groups. The first RPM column uses the idle149 slot; the
other eleven use the off-idle slot. This is an index assignment, not an inferred
numerical RPM/load threshold. Changing axes does not authorize inventing a
replacement region algorithm.

The helper loops through `row <= NumeroRighe` and `column < NumeroColonne`.
For the established software dimensions12/12 this includes all13 stored K rows,
including row12 that the current direct-cell editor does not display. That row
must be included in a manual adjustment and verified backup/restore. Its physical
purpose is not inferred; it must not be described as unused padding or assigned
a fabricated injection-time heading. The native region-table bytes and hash are
retained, not generated from guessed axis cutoffs.

## Whole-table arrows differ from text-entry limits

The complete4746f4 event visits all eight slots. CL=0 adds5 when the current level
is below50; CL=1 subtracts5 when the current level is above−50. It applies the
same coupled helper separately to each eligible region, then refreshes all eight
numeric displays. There is no final clamp to the widget's−50..50 range.

Consequently48 plus5 becomes53, and−48 minus5 becomes−53. Existing raw levels
outside the widget range are retained and follow those native guards. The
editor preserves these semantics rather than silently normalising the level.

Opposite adjustments are not an undo. The retained sequential example starts
with K254 and level0. Requesting level5 skips K259, leaving K254. Requesting
level0 then applies−5, leaving K249 while the level returns to0. Only the original
complete backup reliably restores the original map. Cancel should discard a
staged change; it must not send an opposite adjustment to the ECU.

## Separate acceleration buttons are already implemented

`ButtonMinusClick`474400 and `ButtonPlusClick`474464 are on the acceleration
panel. They move its−50..50 trackbar by5 and use engineering enum116, saved as
`Sez0003.Prt0003`. They are not global149 correction actions. Prado View already
provides their clamped five-point controls in Transient response, backed by the
existing `transient_settings_evidence.json`. The coverage manifest now maps
these two declarations to that implementation. No duplicate adjustment UI or
new interpretation is added here.

## Executed proof and retained vehicle reads

`research/manual_corrections_evidence.py/.json` executes the complete numeric and
whole-table event bodies, original149/K getters/setters, and delta helper. Only
numeric input/display, cursor, form redraw and transport boundaries are modelled.
Every write is intercepted. It verifies1128 numeric cases: all101 requested levels
at all8 tags, boundary/custom starting levels, and representative additional MAP
contexts. It separately verifies26 whole-table cases and the sequential saturation
example. Native wire write order, exact complete map/level results, unselected
slots and flag preservation are asserted. Non-Enter input is inert.

The13×12 region table is read from the hash-checked EXE data and compared with
all native effects. The investigated helpers read that table; this proof does
not assume dynamically regrouped maps or different model dimensions. Native
transport acknowledgement is modelled successful. Failed/uncertain hardware
transactions are covered separately by the simulated owner tests described below. No application entrypoint, import, OS, Wine session or serial device
executes in the harness.

`manual_corrections_capture_evidence.py/.json` verifies21 positive fitted reads:
all13 stored84 rows, all4 signed149 rows, axes55/61, flags3 and clock121=2560.
Framing, checksums and reply sizes are checked. Only request/reply metadata and
payload hashes are published; calibration payloads remain private. Read support
does not establish product visibility or physical/write behaviour. The native
panel is design-time hidden; its wider role/product routing remains separate.

## Implemented workflow and validation

`internal/config/manual_corrections.go` stages both84 and149 while preserving
opaque slots and all13 K rows. Numeric edits and whole-table steps are distinct
operations. Each successive action edits the current full candidate file, so
saturation effects survive even when levels return to their starting values.
No-op drafts preserve the original bytes. Direct entries accept whole levels
−50..50; unchanged custom raw levels are retained. Step guards retain native
overshoot, including48→53.

Review names each changed level and includes all actual K differences. The extra
stored row is labeled “stored row13” without invented physical units. Live
level changes require matching complete84/149 tables,55/61 axes, ordinary flags,
software dimensions and clock121. Missing data blocks the operation. Existing
complete-file restore owns the durable original backup, fresh baseline and
capability checks, programming sequence, acknowledgements and full readback.
Original backup restoration is permitted independently of native delta shape.

The Go native-state tests match all1128 numeric and26 step cases. Additional
staging tests exercise noninvertible sequential actions and incomplete live
reads. Simulated owner tests load both level/map changes and sequential K-only
changes, restore the original backup, and reject races in clock, extra map row
and opaque149 siblings. Rejected acknowledgements and unrelated readback
corruption invalidate the uncertain connection. HTTP/demo tests cover strict
requests, inert staging, comparison, backup, load and original return. The UI
was visually checked in demo mode, including review of the extra stored row.

Physical validation remains on the consolidated vehicle checklist. The broader
goal remains active; OBD remains excluded.

```sh
python go/research/manual_corrections_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/manual-corrections-evidence.json
python go/research/manual_corrections_capture_evidence.py /path/to/transactions.jsonl \
  --output /tmp/manual-corrections-capture.json
```
