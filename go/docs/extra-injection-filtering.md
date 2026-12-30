# Extra-injection filtering

Configuration → Setup → Extra injections now provides the coupled sensitivity,
cut and timing editor. It stages a complete configuration for named review,
automatic original backup, loading and full file/raw readback. No write occurs
when opening the editor, changing inputs, cancelling or reviewing a draft.

The [AEB-authored manual, p.23](https://lpgautosupplies.co.uk/wp-content/uploads/2021/03/AEB-SOFTWARE-MANUAL.pdf)
explains that short extra petrol pulses can otherwise cause excessive gas delivery.
Sensitivity permits adjustment of the gas supplied for those pulses. The installed
8.0 executable establishes the exact flags, records and numeric controls; the older
manual does not establish their encodings or prove fitted firmware effects.

## Recovered controls

| Native control | Established storage and behaviour |
| --- | --- |
| Extra-injection sensitivity | Flag1 mask0x0200 in vector3, inverted: clear means enabled. Checkbox47469c calls500058/enum2 with the inverse of its checked state. No timing reset is issued by this handler |
| Cut extra injections | Flag3 mask1 in four-byte vector192. Handler479cc0 calls500f08/enum0 and disables sensitivity widgets without clearing the stored sensitivity flag or timing values |
| Sensitivity time adjustment | Vector155 is **three unsigned words**, not two. The minus/plus handlers4744c8/47457c change slider position0..18 by one, then set engineering155/index1 to position×0.2ms. Words0/2 must remain intact |
| Recognition threshold | EditRiconoscimentoExtrainiettate is bound by43488b to engineering156, scalar156, field `Iniezione.TempoMaxExtraInjBenz`. It is not155/index0. The native widget accepts0..20ms in0.02ms steps |

`EditTempoExtrainiettate` is a disabled numeric display of155/index1; it has no
bound key handler. Its mere presence does not establish an independent numeric
write path. The established slider positions nevertheless define19 legitimate
native requests for that same indexed setter.

`research/extra_injection_evidence.py` checks96 sensitivity transitions, including
fuel-state neighbours,384 cut transitions with varied Flag3/Flag4 neighbours,
and12,240 timing setter/getter conversions under twelve MAP/diagnosis/sensitivity
contexts. Every external transport call is intercepted. It retains one common
conversion table plus per-context fingerprints rather than duplicating the same
numeric data twelve times. No application UI, OS, serial device or ECU executes.

The observed timebase is2560. Getters return raw-word×2560/1,000,000 milliseconds.
Setters quantize the requested time; defaults and engineering edits must not be
assumed to use the same rounding. For example the native recognition setter
encodes20ms as7812. Future staged controls must compare every native case and
preserve custom unchanged raw values rather than normalizing them on open.

## Physical read evidence

`extra_injection_capture_evidence.json` retains minimal availability evidence
from the already captured official November8 session:3/vector is4 bytes,
192/vector is4 bytes,155/vector is6 bytes and156/scalar is2 bytes. Checksums,
positive status and exact payload lengths were verified during extraction.
Payloads remain private; the artifact contains only request IDs, times, lengths
and hashes. A successful read does not establish control-write acceptance or
physical filtering/cut behaviour.

## Complete configuration compatibility

Turning sensitivity off sets Flag1 mask0x0200. Earlier Prado View compatibility
checks rejected that state. This is a shared complete-file concern, not simply
a missing checkbox: a new toggle cannot be considered usable if readback rejects
its result.

Six additional synthetic core traces cover the sensitivity-disabled states of
all three MAP modes and both master-diagnosis states. Together with the six
previous traces, `audit_extra_injection_profiles.py` verifies395 read descriptors,
1,784 file bindings and774 write calls. Every descriptor, binding and seeded
write value is identical except the intended record3 flag values. The report is
`extra_injection_profile_evidence.json`.

`component_defaults.py --extra-injection-profile-audit` independently executes
553 native component encode/decode entries in the six additional contexts. Their
entries match the prior MAP/diagnosis audit exactly, with no reads of either flag
word. The report is `extra_injection_component_evidence.json`. It establishes
these wrapper/default contexts, not arbitrary product metadata or vehicle effects.

The ordinary compatibility predicate now accepts that one additional mutable bit;
all other unknown bits, unsupported MAP combinations, modules, clocks and protocol
versions remain rejected. Go complete-reader tests additionally compare the two
sensitivity states for all21 ordinary sensor selectors in each MAP/diagnosis
context. Only Flag1 changes, including with a measured pre-injection component
and nonuniform signed bank corrections.

A complete file can change sensitivity, MAP mode, or both. Comparison uses
Extra-injection sensitivity: On/Off for a sensitivity-only change, and names both
options for a combined change. A sensitivity-only restore never normalizes an
existing MAP mode or pressure calibration. MAP changes retain their established
canonical calibration checks. Observed fuel-state bits and Flag2 are preserved
unless an independently reviewed setting changes them. Fresh full flag evidence
is mandatory; malformed or stale flags cannot authorize a load.

The existing owner saves the original backup, repeats full baseline and access
checks, writes the reviewed vector, finalizes/reconnects and verifies complete
file/raw readback. Tests cover a backup-time flag change, corrupted post-load
flags, forward/reverse demo file loading and unrelated settings remaining readable.
Injector preset resets retain their independently proven original profile gate;
read compatibility does not automatically broaden those reset semantics.

## Editor and validation

The small card shows Cut extra injections, Filter extra injections, Gas
extra-injection time and Recognition threshold. Cut mode hides the sensitivity
controls; turning it off reveals their prior configured values. Disabling
sensitivity hides its time input. Hidden inputs do not produce changes, so these
switches do not reset inactive settings. Recognition remains independently
editable, following the native control's availability.

Gas time accepts the nineteen native0..3.6ms positions in0.2ms steps. Recognition
accepts0..20ms in0.02ms steps. Values display in milliseconds, with the actual
stored words retained separately. A request equal to the current displayed value
preserves its original word, including custom/off-grid values. A changed request
must be finite, in range and on the native grid. The codec matches all recovered
nineteen gas-time and1,001 recognition cases. A raw file change that rounds to
the same displayed time includes its tick change in review.

Fresh exact profile flags and complete matching values are required for live
fields. An unavailable155,156 or192 withholds only the corresponding control;
an available but short/stale reply rejects the group rather than fabricating a
zero. All three155 words are checked; a gas-time draft changes only index1.
Cut edits change only Flag3 bit0 and preserve Flag4 and other Flag3 bits. Saved
ordinary-profile files support the same pure draft flow. No engine-stop software
gate is added, and no OBD work is included.

Go tests cover coupled drafts on all twelve flag contexts, native quantization,
custom no-ops, missing/malformed availability, inactive settings, whole-vector
plans and complete readback. HTTP/demo flows stage without writes, load timings,
then enable cut without losing them, retain the original backup and restore the
baseline. Owner tests verify192/155/156 before the programming date, no write
after a backup-time sibling change, and fatal rejection when an untouched third
word is corrupted after load. The full GUI suite and focused owner race checks
cover the new endpoint and projection. The visual pass checks the compact card,
cut suppression, unit-labelled review and a successful simulated timing load.

Physical validation remains on the consolidated checklist. Compare the stored
state and timings with AEB, retain a complete original backup, use a small reviewed
reversible change and restore the original. Readback alone does not establish
an appropriate filter setting, engine behaviour or emissions quality.

## Reproduction

Use `research/make_restore_fixture.py` for the same synthetic baseline used by
the existing MAP audit. Produce twelve copies varying only Flag1 across
9344/1152/1168 and those values with512 set, and Flag2 across137/129. For each:

```sh
python research/trace_native_restore.py EXE SYNTHETIC_INI \
  --map-profile-audit --output TRACE_JSON
```

Run the component conversion audit separately, then compare all twelve core
traces with `research/audit_extra_injection_profiles.py`. The component tool
creates its output only when the destination does not already exist:

```sh
python research/component_defaults.py EXE research/autocal_defaults_evidence.json \
  --extra-injection-profile-audit --output COMPONENT_JSON
python research/extra_injection_evidence.py EXE --output CONTROLS_JSON
```

These commands use the isolated Unicorn/Capstone research environment and the
hash-checked original EXE. The core comparison tool expects the retained
component audit under its documented research filename. No saved private vehicle
configuration, Wine process or connected cable is required for those traces.
