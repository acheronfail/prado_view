# Staged changeover setup

The Gas changeover card stages speed/mode, petrol-to-gas delay, temperature and
the cylinder-transition injection count
through the same complete-configuration comparison and loading flow as the other
editors. It works with fresh ECU reads and saved files on the21 known ordinary
sensor combinations of the existing ECU0x38/legacy0 profile. The legacy direct
changeover API remains available with its original default-curve contract; the
GUI no longer relies on that API to apply these changes.

Normal changeover RPM remains400..3000 in50rpm steps, with the low bit selecting
acceleration/deceleration. The card also offers ordinary **Start on gas**, using
the independently recovered native mode2 path that stores zero. It preserves and
hides inactive petrol-to-gas delay/temperature values. Changed active delay stays
0..250seconds. The optional **Emergency starts allowed** input follows the native
byte213 allowance and capability gate. See [starting controls](starting-controls.md).
Unchanged custom raw values remain intact when editing independent settings; an
explicit new active value must satisfy its input bounds. Unknown profiles cannot be used to invent temperature settings.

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

## Injections between cylinders

The existing Edit action includes one additional numeric field, Injections between
cylinders, when complete record226 is available and matches the configuration.
The field uses0..15 whole injections. No duration, instantaneous mode or physical
firing order is inferred from the count. Missing, short or stale226 evidence
withholds this field while the established changeover controls remain usable.
Saved supported-profile files can be inspected and edited offline.

The installed `EditIstantaneoValueKeyPress` handler47be10 calls indexed engineering
setter50a990 twice:226/index0=0, then226/index2=requested count. Getter50905c reads
index2 unchanged. The DFM sets whole precision and maximum15; translation775
labels the number of injections between cylinder changeovers. Record226 is a
four-word unsigned vector, serialized as `Accensione-Cambio.Prt00250..3`.

Prado View changes words0/2 and preserves words1/3 exactly. A nonzero word0 reset
appears as Changeover transition control in comparison, with its numeric values
and an explanation that AEB clears it when the count changes. The physical meaning
of every possible control word has not been established. The ordinary manufacturer
flag follows the shared editor policy. Explicit unchanged counts preserve the
complete original file, including a custom control word or count outside the
editor range. Changed counts use the native reset. Review alone never writes.
The full-vector restore uses a fresh baseline, automatic complete backup and
verified raw/file readback. No new engine-stop software gate is introduced.

`research/cylinder_transition_evidence.py` hash-checks the installed executable
and executes the complete Enter handler for288 synthetic cases: six ordinary
MAP/diagnosis profiles, every0..15 input and three initial control values
(0/1/65535). Only numeric-widget input/display calls are simulated; native indexed
setters/getter run, all transport is intercepted and no actual GUI/OS/ECU is
accessed. The artifact retains exact write descriptors, untouched sibling words
and routine fingerprints. It does not establish firmware changeover behaviour.

Go tests compare the cases, preserve custom no-ops, exercise representative
complete plans/readback and check missing/malformed/stale vectors. HTTP/demo
tests combine the count with selected-curve temperatures and warm start, stage
without writing, retain the original complete backup, load/read back and return
to baseline. Transport-owner tests check backup before writes, whole226 then
date ordering, the control reset and siblings, and corrupted readback rejection.
Visual validation checks limits, named injection-unit comparison and simulated
loading. Physical validation remains in the consolidated checklist.

## Petrol/gas overlap

The Gas changeover card includes Petrol/gas overlap when actual scalar109 is
available and matches the complete file. One numeric input uses seconds with
0.02-second steps from0 to2, matching AEB's EditSovrapposizione widget. Field
`Accensione-Cambio.TempoSovrapposizione` stores twenty-millisecond ticks. The
staged API uses integer milliseconds and rejects values outside0..2000 or off
that grid. Existing custom byte values remain readable and exact on no-op edits.
Missing, short or stale109 withholds this field without disabling other settings.

Constructor43452b binds the numeric widget to engineering enum109; it uses the
shared Enter handler. `research/changeover_overlap_evidence.py` hash-checks the
EXE and executes606 complete setter/getter conversions: every UI step on six
ordinary MAP/diagnosis profiles. Transport is intercepted and no UI/OS/vehicle
code runs. The retained November8 vehicle capture includes scalar109 reply00,
so actual availability on the fitted ECU is established independently of file
defaults. This does not establish its physical changeover effects.

The existing complete-configuration owner performs fresh baseline checks,
automatic backup, ordered writes and full file/raw readback. Owner tests verify
109 before the programming date, no writes after a backup-time109 change, and
fatal rejection of corrupted final readback. Go option tests compare all native
cases, unrelated fields, custom no-ops and independent availability. HTTP/demo
checks combine overlap with the other changeover edits, review without writes,
load with an original backup and return to baseline. Physical validation remains
on the consolidated checklist; no engine-stop software gate is introduced.

## Start & Stop vehicle adaptation

The Gas changeover editor adds one Start & Stop checkbox, following AEB's native
CheckStartAndStop control. This is a vehicle adaptation setting; it does not start
or stop the engine. Native handler479ae8 calls flag setter500f08/enum12, which
sets or clears Flag3 mask0x1000 in four-byte vector192. Flag4 and every other
Flag3 bit are preserved. No temperature reset or dependent parameter write is
performed. Manufacturer configuration is cleared on an actual staged mutation.
Unchanged explicit values preserve the file byte-for-byte.

On live reads, the field additionally follows native visibility predicate507978:
complete available capability194, byte7/mask0x40. The actual four-byte192 reply
must match the file's Flag3 and Flag4 words. Missing, malformed or stale evidence
withholds only this optional field. Saved ordinary-profile files support offline
editing without presenting file defaults as ECU capability evidence. Native
complete-file restoration remains independently defined; a visibility predicate
is not treated as a prohibition on AEB's bulk flag serialization.

`research/start_stop_evidence.py` verifies192 native setter/getter transitions on
six ordinary MAP/diagnosis profiles, varied neighbouring flags and both toggle
states, plus512 native capability cases. All transport is intercepted. The
published handler and refresh/capability call are linked statically; no actual UI,
OS, serial operation or engine behaviour executes. The retained fitted194 capture
has this capability bit set; this establishes ECU capability, not whether the
vehicle itself has an engine stop/start system.

A single flag change reviews as Start & Stop: Off → On (or On → Off). Combined
warm-start/startup-diagnosis edits show their changed named options together,
rather than an unexplained Flag3 number. Unknown flag changes retain raw review.
The existing complete owner backs up, checks freshness, writes the full192 vector
and verifies file/raw readback. Tests cover backup-time flag changes, corrupted
readback, preserved neighbour bits, combined drafts, no writes during review,
original backup and restoration. The visual pass checks the checkbox, named
review and successful simulated load. Physical validation remains pending.
