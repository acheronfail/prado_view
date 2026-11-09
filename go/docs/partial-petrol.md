# Partial petrol at high RPM

Configuration → Petrol operation now includes AEB's Partial petrol checkbox in
the existing At high RPM section. Its saved meaning is inverted Flag2 mask0x2000:
On clears the bit; Off sets it. The UI shows On/Off and hides inactive timing
fields. Opening, editing and reviewing only stage a file; loading uses the
existing original-backup, fresh-comparison and complete verified restore owner.
Physical operation remains unvalidated.

## Dependent behaviour

The native checkbox branch, real VCL SetChecked/Click dispatch and DFM binding
are established in [petrol extension routing](petrol-extensions.md). Turning
partial petrol Off selects the Gas radio if it was not already selected. That
callback clears contribution bit0x80 and sets high RPM8500, upper RPM9000,
contribution160/1 to zero and threshold160/3 to11719 ticks. Time words160/0 and
160/2, idle RPM, other flags and all unrelated file values survive.

An already-selected Gas radio does not invoke the callback. Gas-classified
custom RPM/timing words are therefore preserved when only partial petrol changes.
An unchanged checkbox also preserves raw data. Enabling partial petrol does not
invent a new high-RPM mode or reset limits. A later explicit mode selection in
the same editor follows the checkbox callback and applies its native defaults,
including when it returns to the originally displayed mode.

The complete-file loader restores the values in a saved file; it does not rerun
selector presets. This is necessary to return an original custom backup exactly.

## Complete-file compatibility

`audit_partial_petrol_profiles.py` runs complete synthetic native core load/read/
write under384 combinations: three MAP modes, both sensitivity states, both valve
states, both Monofuel states, eight diagnosis/idle/contribution combinations and
both partial-petrol states. Flag3/4 and factory metadata remain fixed. Every
context has395 read descriptors,1784 file bindings and774 core writes; only the
record3 flag values differ. Four bounded independent workers run the traces.

The independent `component_defaults.py --partial-petrol-profile-audit` checks
all384 contexts and all553 module0 encode/decode entries. They are identical,
with no flag-word reads observed. Other strategies, arbitrary component metadata,
firmware acceptance and physical behaviour are not established by these audits.

The ordinary read/file profile now admits the audited partial-off bit. Injector
preset and strategy editors retain their independent reset-profile restrictions;
read compatibility does not enable unproven preset execution.

## Live gates and validation

Entry/editing requires the supported identity/profile plus fresh matching flags,
all160/161/100 words, and native feature21≥2 or194 byte16 mask1/2. Partial petrol
uses the union of the existing idle/high and contribution capability predicates.
Its native dependent Gas reset is permitted with contribution-only capability;
that exception does not authorize an independent direct Gas selection.

Named review displays the inverted On/Off state and dependent changes in RPM/ms.
Requested flag changes cannot be silently skipped if the shared flag record
becomes unavailable. The existing owner saves the original before writing,
rechecks after backup, validates ACK/readback, finalizes/reconnects and verifies
the complete raw configuration. Failure and concurrency tests cover post-backup
flag/sibling races and corrupted untouched words. API/demo tests confirm staging
does not write, loading works and the original custom backup returns exactly.
Visual inspection verifies the simple checkbox, dependent mode/field changes,
four-setting review and successful demo load. The consolidated vehicle checklist
retains physical validation.

```sh
python research/make_restore_fixture.py --output /tmp/partial-baseline.ini
python research/audit_partial_petrol_profiles.py /path/to/__out_release_S.exe \
  --baseline /tmp/partial-baseline.ini --output-dir /tmp/partial-core --workers 4
python research/component_defaults.py /path/to/__out_release_S.exe \
  research/autocal_defaults_evidence.json --partial-petrol-profile-audit \
  --output /tmp/partial-components.json
go test ./internal/config ./internal/acquisition ./internal/gui -run TestPartialPetrol
```
