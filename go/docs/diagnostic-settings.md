# Diagnostic configuration

Configuration → Diagnostics → Edit diagnostics stages “Run diagnostics at
startup”. The live fault display and Clear faults action remain separate.

Native checkbox `CheckDiagnosisClick` at4ab29c calls setter500f08/enum13.
That sets or clears mask0x2000 in `Generale.Flag3`, the first unsigned word
of vector192. All other Flag3 bits (including warm start), Flag4, diagnosis
enablement28, response masks31, fault records29 and temperature limits81 remain
unchanged. The native setter also clears the manufacturer-configuration flag
when appropriate; the shared staged workflow already retains that behaviour.
Unchanged inputs preserve the complete file byte-for-byte.

AEB's visibility predicate507954 requires an available capability reply and
byte7 mask0x20 of record194. Live projection follows that predicate and requires
fresh exact flag192 bytes plus the supported ordinary MODELLO_2568D profile3.
Saved-file editing uses the recovered file field; it does not establish live
capabilities. The shared owner still performs fresh comparison, durable backup,
post-backup guards, ordered load, restart and complete exact readback. No new
engine-stop software restriction is introduced.

`research/diagnostic_settings_evidence.py` hash-checks the installed executable
and isolates eight native flag transitions over varied sibling bits, plus all
four availability/capability cases. The checkbox-to-setter link is checked by
instruction bytes. Serial calls are intercepted, and every observed write must
be192 or manufacturer metadata53. No GUI, entrypoint, import or OS code runs.

Go tests compare complete drafts with the native cases, preserve every unrelated
field, reject stale/missing evidence, verify single-vector plans and full
readback. HTTP/demo tests cover staging without writes, named review, durable
original backup, load, return to baseline and invalid requests. Physical startup
diagnostic behaviour remains pending on the consolidated vehicle checklist.

## Master diagnosis: recovered behaviour

`research/master_diagnosis_evidence.py` now verifies the actual legacy handler
and installed Resources.dll product selectors. Both binaries are hash-checked.
The native pure personalization decoder and lookup functions execute in a
separate emulator; no DLL initializer or OS call runs. All three relevant
installed selectors are false. Thus this installed build uses the legacy defaults,
not the conditional custom-resource path.

`CheckDiagnosiClick`4ab014 calls500058/enum11, setting/clearing Flag2 mask8
(record3's second word). Enabling produces137/0x89; disabling produces129/0x81.
GasScope now supports both states, keeping every other profile bit strict. The
master control is available only with fresh profile3, detection28 and all three
five-byte response31 rows matching the complete document. A master change cannot
load if any required detection/response evidence is unavailable, even when other
file differences could otherwise be skipped as unsupported.

The native handler resets five detection bytes in28 and only the3×3 block of
response matrix31. Every action outside that block is preserved. Eight native
cases cover enable/disable and both optional legacy product selectors:

| Enable state / product selectors | Detection bytes | Response row0, columns0..2 |
| --- | --- | --- |
| Disabled, any legacy selectors | 0,0,0,0,0 | 0,0,0 |
| Enabled, installed selectors | 249,9,0,0,0 | 255,0,0 |
| Enabled, selector0x80000 | 249,9,1,0,0 | 255,0,1 |
| Enabled, selector0x10000 | 249,25,0,0,0 | 255,16,0 |
| Enabled, both selectors | 249,25,1,0,0 | 255,16,1 |

The other two reset response rows are zero in all cases. No fault29 or threshold81
write occurs. Manufacturer metadata53 can change. The synthetic source varies
every pre-existing response cell, so preserving the out-of-block cells is checked
rather than inferred from zero-filled memory. The handler's checkbox/string
boundaries are modelled; its real flag/mask setters execute with intercepted
serial calls. This is offline evidence, not firmware or vehicle validation.

A separate native core profile audit loads otherwise identical synthetic files,
runs native mode2 reads and mode8 writes with flags137 versus129. All395 read
descriptors,1784 file bindings and774 write layouts match; the only changed write
value is record3's second word. The audit preserves seeded values at modelled read
boundaries; the metadata-width probe remains unresolved. Go complete reads across all21 ordinary sensor combinations retain every
component value when only the diagnosis bit changes. Selected-curve editors,
map/engine/pressure controls, complete plans and exact readback are tested in the
disabled state. The demo acquisition lifecycle covers disable, backup, re-enable
and restoration of original custom masks. These remain offline/simulated results;
physical validation is still required.

Evidence is in `research/diagnosis_profile_evidence.json`; reproduce it with
`trace_native_restore.py --diagnosis-profile-audit` on the two synthetic files and
`audit_diagnosis_profiles.py enabled.json disabled.json --output report.json`.
Use `make_restore_fixture.py` to create the baseline, changing only Flag2 to129
for the disabled file. The ordinary trace mode remains unchanged.

The special custom-resource path still needs independent recovery if a future
product selector0x800000 and native identity0x23 require it. It calls54fae8, resets
the full internal action storage, loads resource-based detection/action values
and writes a different block. It is not used by this installed ordinary build.
Per-fault editing also needs actual GUI bindings and capability rules established;
serializer fields alone do not establish that AEB offers editable per-fault switches.

## GasScope master control

Configuration → Diagnostics → Edit diagnostics exposes “ECU diagnostics” alongside
startup checks where each is independently available. Changing the master option
shows a reset notice; review retains the main On/Off change and puts detection
and response mask differences in an expandable group. No-op requests preserve
custom masks. Startup checks can be edited in the same draft without changing
warm-start flags. Complete file loading can restore the original custom masks;
re-enabling the master option itself installs AEB’s legacy defaults.

The native default detection masks do not enable the high-temperature diagnosis
bit. Consequently a master reset can remove the high-temperature control from
the Temperature card, just as its existing enablement gate requires. The actual
temperature threshold bytes are preserved. This operation never clears faults.
