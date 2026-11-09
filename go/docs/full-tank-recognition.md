# Full-tank recognition

The gas-level editor supports AEB's full-tank recognition checkbox on the
ordinary MODELLO_2568D profile, with fresh availability/capability evidence.
This enables the ECU's existing recognition feature; it does not infer tank
volume, change empty/full calibration or command any fuel transfer.

## Native mapping and applicability

Published `CheckRiconoscimentoPienoClick` resolves to48a9fc. The complete handler
reads the checkbox and calls5015cc with enum6. That setter changes mask0x1000 in
the DWORD cache at236c, preserving2370. Native5014fc/enum6 reads the same bit;
43b242 updates the checkbox from that getter. The native schema independently
maps these cache fields to saved `Generale.Flag5/Flag6`, two little-endian words
in vector250. This is distinct from Flag3/4 in192: Start & Stop happens to use
mask0x1000 in Flag3, but full-tank recognition must never mutate that vector.
The setter can also clear manufacturer configuration through its usual helper.

The native visibility branch4379a4 checks0xc305ef mask0x10. The capability cache
copy510934 takes30 bytes from object23c8 to0xc305e0; this is194 byte15/mask0x10.
A positive, correctly shaped250 reply matching both saved words is also required
before live editing. Capability absence suppresses editing; an enabled measured
setting can still be displayed. Files can be staged offline, and connected
comparison independently checks fresh capability and vector availability. Other
product profiles remain outside this typed editor's established mapping.

`research/full_tank_evidence.py/.json` executes the complete checkbox/setter,
native getter, display branch and visibility branch using synthetic state and
intercepted transport.48 flag transitions span neighbouring bits, both states
and varied Flag6 words;256 byte values prove the visibility mask. The dynamic
record ID global is explicitly initialized to the independently recovered
version0 native-schema binding250; the probe does not claim to execute model
initialization or an actual ECU. No application entrypoint, OS or serial call
executes.

The retained official capture in `full_tank_capture_evidence.json` shows the
fitted ECU has **no full-tank capability** and returns a canonical unavailable250
reply. Both framed checksums and payload lengths were verified offline. The
control therefore stays absent on that captured profile. The demonstration ECU
explicitly supplies synthetic250 and capability evidence so the workflow can
be exercised without implying fitted-vehicle support.

## Review, load and validation

The option shares **Edit level sensor**, Cancel and Review changes; it adds no
new page or top-level action. A single mutation reviews as **Full-tank
recognition: Off → On**. A no-op preserves the original file byte-for-byte.
Changing this option leaves selector, thresholds, native18 endpoint references,
Flag3/4 and all other bits untouched. The complete loader backs up the original
file, preserves Flag6, verifies individual writes and checks the complete
configuration after finalisation/reconnect.

The owner now revalidates runtime capability support and every planned source
read after backup, before entering programming mode. Runtime evidence is outside
the file comparison and can change independently. Missing or changed planned
records and a lost capability reject the operation before writes; tests cover a
backup-time capability race as well as changed flags and a corrupted sibling
after restart.

Go tests compare native results, sibling preservation, no-ops, all capability
bytes, unavailable/malformed/stale evidence, named review, the exact250/53 plan
and readback. HTTP/demo tests exercise staging without mutation, backup/load and
return to baseline. The visual pass checks the compact checkbox, named review
and successful simulated load. Physical testing is applicable only to a vehicle
whose ECU advertises this feature; retained fitted-ECU evidence does not.
