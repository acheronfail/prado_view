# Gas-level sensor investigation

The ordinary complete configuration already reads and preserves selector36 and
four-byte threshold vector37 (`SensoreDiLivello.TipoSensore`, `RifSensore0`…`3`).
Positive official reads of both are retained as hashes/lengths in
`research/level_sensor_capture_evidence.json`. A dedicated level-sensor editor is
not implemented yet. These findings establish its codec and reset dependencies;
choice visibility/product routing and the UI/verified edit flow remain work.

## Native encodings, reset and scale

`research/level_sensor_evidence.py` executes native selector setter5038dc,
threshold setter503984/getter503958, and the complete Confirm handler450d54 in
isolation. All transport is intercepted. Synthetic UI/resource/dialog operations
are modelled and finalisation4fd5ac is a recorded boundary, not executed. This
does not execute AEB, its entrypoint, any OS call or a serial device.

The19-entry tableb8f538 maps native **choice IDs**, not visible row positions, to
these selector bytes:

```
129, 2, 133, 0, 6, 7, 136, 137, 138, 139, 140, 13, 142, 143, 4, 131, 193, 66, 68
```

The combo450ae0 gets the choice ID from the item-associated object. Its DFM's four
original strings are insufficient to recover the runtime dropdown. Runtime code
44133f–441ab9 conditionally builds the items using product and capability data;
several displayed names are aliases under different IDs. Do not use row number
as selector code or expose an unverified list of19 hardware options.

Selecting IDs0–13 resets all four thresholds using tableb8f588 and the native
setter. IDs14–18 preserve them. The same explicit selection resets a preset even
when its selector byte is already current: all19 same-selection paths are checked.
A client must distinguish cancelling an edit from explicitly applying a preset.
If a new UI treats selecting the current value as a no-op, it must offer the
native reset operation explicitly rather than silently lose that function.

Bit128 of36 determines the display conversion. When set, displayed value is
`255 - stored byte`; otherwise the byte is displayed directly. The setter applies
the same inverse and preserves the other three points. All256 requested values
at all four indices under both directions are verified (2048 setter/getter cases).
Preset entries in the constant table are passed through this setter too; they
must not simply be copied to the saved raw vector.

Native450c60 exposes the custom panel for ID5 or IDs14–18. Confirm450d54 requires
four strictly descending **displayed** values when bit128 is set, strictly
ascending otherwise. Equal or out-of-order values produce a message and no
threshold write/finalisation.12 accepted/rejected examples are executed. The
native labels, in index order, are **Reserve, 1/4, 2/4, 3/4**. The numeric controls
use whole sensor counts0–255, not percentages, volts or ohms. No additional
engineering conversion is inferred from the sensor's name.

## Remaining work

1. Resolve runtime item construction and its product/capability gates. In
   particular, ID5 has an additional confirmation under a fuel flag. Native
   literals include AEB, CARTESIO,0–90ohm, Sensata/WPG-4 aliases and resistance
   presets, but the full selected-product list is not established yet.
2. Implement the staged selector/preset and custom threshold editor with the
   distinction between displayed and saved values, dependent resets, named
   comparison, original backup and verified complete readback. Preserve inactive
   custom values and every unrelated setting.
3. Investigate MIN/MAX/FIND and full-tank recognition separately; their controls
   are not implied by the threshold codec. Full-tank checkbox48a9fc uses5015cc
   enum6, a different flag family from the new engine options.
4. Compare the resulting UI/readings with AEB and validate reversible edits during
   the consolidated car session. Positive36/37 reads alone do not validate writes
   or the accuracy of a physical tank gauge.
