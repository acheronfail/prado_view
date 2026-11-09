# Staged changeover setup

The Gas changeover card stages speed/mode, petrol-to-gas delay and temperature
through the same complete-configuration comparison and loading flow as the other
editors. It works with fresh ECU reads and saved files on the21 known ordinary
sensor combinations of the existing ECU0x38/legacy0 profile. The legacy direct
changeover API remains available with its original default-curve contract; the
GUI no longer relies on that API to apply these changes.

Requested speed remains400..3000rpm in50rpm steps, with the low mode bit selecting
acceleration/deceleration. Delay remains0..250seconds. The existing card keeps
start-on-gas read-only rather than displaying it as acceleration. Existing raw
settings outside input bounds can still be inspected and repaired by an explicit
in-range draft. Unknown profiles cannot be used to invent temperature settings.

Temperature inputs remain−40..120°C. Native engineering dispatcher509760/enum15
uses gas inverse4f65c0 in the established ordinary ECU0x38 branch; getter507eac
uses the matching gas forward helper. Preserve this binding despite the familiar
"Reducer temperature" UI label. All three known gas curves are supported; the
reducer selector does not change this branch's arithmetic.

The editor previews the actual stored integer temperature. For example79°C can
encode and display80°C. Review and final projection use the stored value. Selecting
the current displayed temperature preserves its exact original ADC instead of
re-encoding it; omitting temperature preserves it while editing other fields.
Fresh scalar15, flags and selector evidence are required before the live control
is offered. Fresh speed/delay bytes are checked against the assembled document.

`EditChangeoverSetup` is a pure file transformation. It stages only requested
settings and clears the manufacturer-configuration flag on an actual mutation,
as the other native-derived staged editors do. No-op requests preserve the file
byte-for-byte. The common owner performs a new complete comparison and backup,
post-backup baseline checks, access/override guards, native load/finalise/reconnect
and complete file plus exact payload readback. A selector change during backup
invalidates the draft before any write. No engine-stop software gate is added.

## Evidence

`research/changeover_temperature_evidence.py` hash-checks the executable and
executes the complete native engineering setter/getter dispatch for enum15 on
synthetic ordinary-profile state. All483 integer inputs across the three gas
curves (161 per curve) retain raw ADC and actual displayed temperature. Serial
calls are intercepted; no entrypoint, GUI, imports, OS or port runs. The explicit
53-bit x87 setting matches the other arithmetic harnesses. Output:
`research/changeover_temperature_evidence.json`.

```sh
python research/changeover_temperature_evidence.py /path/to/__out_release_S.exe \
  --output research/changeover_temperature_evidence.json
```

Go option tests compare every native case on each of the seven reducer selections.
All21 profile plans verify byte preservation, bounded inputs, original bank trims
and complete readback. Owner tests cover all three gas curves, backup-before-write,
recording evidence and a sensor race during backup. HTTP/demo tests exercise
staging without writes, saved-file controls, review, original backups, load and
return to baseline. Visual review confirmed the nondefault-curve input preview,
shared comparison and successful simulated loading.

Physical validation remains on the [consolidated checklist](vehicle-test-checklist.md).

## Start on gas when warm

The same Gas changeover editor now stages AEB's warm-start option. Checkbox
handler479940 calls flag setter500f08/enum1: bit1 (mask2) in `Generale.Flag3`,
record192's first unsigned word. All neighbouring Flag3 bits and the second
Flag4 word are preserved. Toggling either on or off resets the threshold to60°C;
an explicit subsequent threshold edit overrides that reset. Unchanged inputs
preserve their exact stored bytes. This remains distinct from zero-RPM permanent
start-on-gas mode; that mode does not expose this editor.

Threshold dispatch509760/enum195 uses the selected gas curve's inverse4f65c0;
getter507eac uses the matching forward conversion. `TemperaturaGasCaldo` is
scalar195. The native widget accepts20..70°C in1°C steps. The editor previews
quantisation and reviews actual stored Celsius. On a live ECU, the temperature
input additionally follows predicate507b4c: available30-byte capability vector194,
byte10 mask0x20. The toggle still has its native reset when that input is hidden.
Fresh flags192, threshold195, selector134, changeover16 and profile3 must agree
with the assembled configuration before live warm-start controls are offered.
Saved-file drafts retain engineering editing without inventing live capabilities.

`research/warm_start_evidence.py` isolates153 native threshold dispatch cases
(51 across each gas curve), eight flag transitions with varied neighbouring bits,
and four capability cases. The GUI checkbox's bit setter and60°C reset call are
linked statically to the isolated routines; no GUI or serial code executes.
Go tests compare those cases on all21 ordinary sensor combinations, exercise
no-op ADC preservation, changed/unchanged threshold plans and complete readback.
HTTP/demo tests cover warm-start staging, named comparison rows, backup,
combined changeover loading, return to baseline and invalid nested requests.
Vehicle warm-restart behaviour remains unvalidated; use the consolidated checklist.
