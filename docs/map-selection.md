# Selected-region K-map adjustments

Calibration map → Edit map supports dragging a rectangular region, Shift-clicking
its opposite corner, or Select all. Step is a whole K-point increment1..254.
The − / + buttons update the staged cells; Review changes uses the existing full
configuration comparison, original backup and verified load. Cancel discards
staged changes. Direct K-value entry remains available for a single cell.

This is distinct from Adjust by load: selected-map arrows modify84 cells without
changing149 load levels. Only the12 visible rows participate; the extra stored
row is preserved. Each step uses the current draft, so successive steps retain
native saturation effects rather than collapsing into a final net delta.

## Native evidence

The primary form binds ButtonMappaKUpClick47ff60 and Down47ff68 to the shared
47ff70 event. It parses EditMappaKStep text, obtains the VCL selection rectangle,
subtracts header indices, and visits the selected cells row-first. The original
5019d4 getter and501a18 setter update each cell. The DFM step bounds are1..254.
The event then refreshes the form and grid.

The setter uses unsigned comparisons. Exactly0 stores0;1..255 store themselves;
values above255 **and negative arithmetic results store255**. It does not skip
out-of-range cells like manual load corrections. Prado View preserves this measured
behaviour and displays a contextual status when a decrement underflows. Changes
remain staged, visible in the grid and reviewed before loading.

`research/map_selection_evidence.py/.json` executes144 complete events across
three ordinary flag contexts, six selection rectangles, four step sizes and
both directions. It asserts exact wire cell order/values, complete13-row map
state, unchanged16 correction slots, flags and refresh calls. UI selection/text,
cursor, redraw and transport boundaries are explicitly intercepted. The original
map accessors and metadata helpers execute. No entrypoint, OS, Wine, real serial
or application window executes. This proof supplies a selection rectangle; it
does not prove native mouse/keyboard handling or unsupported map variants.

Frontend tests compare every native case, reversed rectangle corners, repeated
steps, invalid step values and underflow. Existing Go map staging, original-backup
and full restore ownership remain the only write path. Vehicle validation remains
on the consolidated checklist. Axes, map variants, adaptation grids and reset
commands remain independent investigation work; no new semantics are inferred.
