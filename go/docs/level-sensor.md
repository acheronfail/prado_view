# Gas-level sensor investigation

The ordinary complete configuration already reads and preserves selector36 and
four-byte threshold vector37 (`SensoreDiLivello.TipoSensore`, `RifSensore0`…`3`).
Positive official reads of both are retained as hashes/lengths in
`research/level_sensor_capture_evidence.json`. The dedicated level-sensor editor is
implemented offline in Setup, with native preset resets, custom counts, named
review, original backup and complete verified load. Vehicle validation remains.
MIN/MAX/FIND and full-tank recognition remain separate work.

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
441343–441a89 conditionally builds the items using product and capability data;
several displayed names are aliases under different IDs. The installed list is
now verified independently below. Row number is never used as the selector code.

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

## Installed choice list and editor

`level_sensor_choices_evidence.py/.json` maps the EXE loader's imports to
Resources.dll's `_GetPersData` and `_GetSubCliCode`. Guarded pure `_InitPers` plus
lookup execution verifies that the installed program string remains empty,
GetPersData returns false and SubCliCode returns0. The DLL entrypoint and imports
never execute. Native441343–441a89 then executes under eight available/capability
contexts with synthetic strings/UI. The installed model38 list is:

| Name | Native choice ID | Selector byte | Behaviour |
| --- | ---: | ---: | --- |
| AEB |0|129| Native preset |
| CARTESIO |5|7| Native preset plus custom editing; only with available194 byte8 mask4 |
|0–90ohm|1|2| Native preset |
| Non-standard |14|4| Preserve stored points; custom editing |
| Non-standard inverted |15|131| Preserve stored points; inverse display/custom editing |

The new editor implements this installed list under the established ordinary
MODELLO_2568D profiles. The additional ID5 confirmation checks Flag1 mask0x0002,
which is clear in every supported ordinary profile; it is not inferred to be a
fuel-type bit. Other personalisations and model32 aliases remain separate contexts.
No raw-code dropdown or unverified hardware choices are exposed.

Changing a preset previews its four native default values. **Reset thresholds**
explicitly reapplies the current preset; selecting the same type without Reset
preserves current data. A reset that changes no stored settings needs no load.
Custom types show only the sensor and four whole-count inputs, with directional
validation. A custom-to-custom change preserves raw counts; changing direction
changes their displayed scale. Existing inactive/custom values are preserved
unless a preset or explicit Confirm replaces them. Thresholds unchanged by a
draft are preserved even if their existing order is nonstandard.

Live projection requires exact available36/37 data and fresh ordinary profile
context. CARTESIO choices/loads additionally require the native capability. A
file-only draft may include it, but connected comparison checks the actual ECU.
Other raw level profiles remain handled by the established complete-file loader;
they are not reinterpreted as an installed named choice or preset. The dedicated
editor does not fabricate values or offer editing for those unknown profiles.
Known-choice reviews show sensor names and displayed threshold counts; changing
a standard preset is distinct from arbitrary standard-threshold editing. The
latter remains unavailable in the typed editor, while native complete-file raw
restoration retains its separate semantics.

`level_sensor_profile_evidence.json`, reproduced by
`audit_level_sensor_profiles.py`, compares complete native core file-load/read/
write traces under all five selector states.395 descriptors,1784 bindings and774
writes retain identical layouts; only the36 value changes when raw thresholds
are held fixed. This is a core schema check; component metadata is unchanged and
arbitrary product/firmware behaviour is not claimed.

Config tests compare all2048 native scale cases, the installed dropdown and
Confirm guards, exact raw preservation, presets/reset/no-op behaviour, malformed
inputs/capabilities, complete restore plans and readback. Owner tests cover an
original backup before writes, a raced threshold after backup preventing writes,
and an unrelated pulse corrupted after finalisation invalidating the session.
HTTP/demo tests cover strict drafts, named comparison, backup/load and baseline
restore. The visual pass checks the compact editor, inverted values, invalid-order
feedback, cancellation, review and successful demo loading.

## Remaining work and vehicle validation

MIN/MAX/FIND and full-tank recognition are separate workflows; their controls are
not implied by the threshold codec. Full-tank checkbox48a9fc uses5015cc enum6, a
different flag family from the engine options. Alternate product lists remain
research work. Compare current sensor and displayed counts with AEB; then use a
complete original backup for a reversible supported edit/load/readback/restore
and restore the fitted sensor before running. Positive36/37 reads and protocol
readback do not establish the accuracy of the physical tank gauge.

The [endpoint/FIND backend investigation](level-range.md) now recovers native18
capture persistence, live guards and rounded calculation. Verified acquisition
capture and staged calculation helpers exist; guided UI dispatch and final FIND
clear/readback integration remain unfinished.
