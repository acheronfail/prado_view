# Injector heating

The ordinary injector-heating switch is implemented offline in Setup. It stages
one flag change, uses the existing named comparison, saves the original complete
configuration before loading, and verifies the complete readback. Vehicle
validation remains pending. Temperature threshold, peak duration and pulse
period are measured read-only values; this is partial heating parity, not a
complete parameter editor.

## Native evidence

`research/heating_evidence.py` executes the hash-checked native checkbox479dbc,
flag setter/getter and453868 refresh with synthetic objects. Every transport is
intercepted. The checkbox synchronisation helper56eaa4 suppresses events while
setting its peer, so does not recursively issue another write. The init guard
suppresses changes. All768 combinations preserve unrelated flags, all219/231
cache entries and inactive settings. Flag3 bit64 is the only setting changed;
record192 contains Flag3 and Flag4 as two little-endian words.

Native capability507810 requires available194 and byte6 bit1. Both the live
projection and restore comparison use fresh capability data. File-only staging
is allowed; loading still checks the connected ECU. Optional measured vectors
must match every saved sibling when available. Unavailable data never becomes
a fabricated live value. Enabling heating neither resets nor edits parameters.

Legacy record219 contains six words saved as `Iniezione.Prt00070` through`75`.
Index0 is peak duration in microseconds; index1 is pulse period in milliseconds.
Record231 contains four bytes (`Iniezione.Prt00080` through`83`); index0 uses the
selected **gas** temperature curve. Native getter509629/4f6454 forward results
are retained for all256 bytes under three gas profiles. Values outside the
calibrated curve are omitted. UI whole-degree rounding follows the native
numeric display. The inverse50b00a/4f65c0 is researched, but no temperature editor
is exposed yet.

## Remaining parameter and product routing

The DFM bounds are insufficient: runtime435d14 sets the legacy minimum to0 or
−20°C depending on the product predicate, with maximum50°C. The advanced widget
uses−20..80°C. The product token is populated through4c124e/567990 and the
personalisation route; its actual runtime branch has not been proven. Do not
choose a guessed bound or describe the switch as complete heating parity.
Peak/period visibility also depends on product/injector routing. Resolve these
paths before exposing parameter changes. The advanced pre-injection parameters
use separate241 indices and are not implied by available legacy vectors.

The advanced panel gate437a8f uses194 byte10 bit2. Valve preactivation visibility
at4530b0 uses194 byte16 bit4. The retained official fitted-ECU capture advertises
ordinary heating but neither of those two panels. Its minimal retained evidence
in `research/heating_capture_evidence.json` contains lengths, checksums verified
at extraction, hashes and derived booleans; private payloads remain excluded.
This classifies the fitted capture, not every AEB ECU. Valve write semantics and
other product contexts remain research work; no generic flag profile is widened.

## Validation

Config tests compare all768 native toggle cases, preserve unrelated file fields,
check fresh vector/capability data, exercise exact192/53 restore plans, and compare
all native forward gas-curve values in the calibrated domain. Owner tests verify
backup precedes writes, a changed Flag4 after backup prevents writes, and corrupt
untouched219 pulse data invalidates the post-load session. GUI tests cover
stateless drafts, named comparison, original backup, load and baseline restore.
The demo visual pass checked the compact card, conditional measured values and
single-setting comparison/load. These are offline results, not physical tests.
