# Transient response settings

Configuration → Transient response exposes acceleration response and idle-entry
leaning, Mazda leaning, cut-off return correction and petrol after cut-off through the shared draft/review/backup/load/readback workflow. Neither
staging nor review writes to an ECU. No new engine-stop software gate is added.

## Acceleration response

AEB's ButtonMinusClick474400 and ButtonPlusClick474464 move the native trackbar
by−5/+5 and call engineering setter509760/enum116. Its trackbar limits are−50/+50.
On the ordinary legacy profile the setter truncates directly to a signed byte;
getter507eac returns that level unchanged. The file field is `Sez0003.Prt0003`,
scalar116. Prado View retains signed values and does not label this level as percent.

The [AEB-authored manual, p.24](https://lpgautosupplies.co.uk/wp-content/uploads/2021/03/AEB-SOFTWARE-MANUAL.pdf)
explains the response direction: minus filters sudden petrol-timing changes more,
while plus follows them faster. The Prado View stepper labels those two directions
and uses native five-level button steps, clamped to the native range. Current
stored values are retained until edited; no-op drafts preserve exact file bytes.
The older manual establishes the intended meaning; the installed8.0 executable
establishes the parameter and scale.

## Idle-entry leaning

The native percentage widget accepts1..99. `CheckSmagrimentoMinClick`476b38 sets
engineering enum180 to6 when enabled and0 when disabled. Both setter509760 and
getter507eac preserve the integer directly in this ordinary branch. The field is
`Emulazione.SmagrimentoMin`, unsigned scalar180. Zero represents Off. An explicit
percentage can follow the native6% initial value in the same draft.

The UI exposes each setting independently only when its actual record is available.
It checks fresh profile3 and exact22/106/116/136/137/180 bytes against the assembled configuration;
file defaults do not establish live support. Supported ordinary flags include both
master-diagnosis states137/129. Unknown profiles and malformed live payloads fail.
Only requested scalar values and the native manufacturer flag change; maps,
injector settings, diagnostic masks, temperatures and other transients remain intact.

## Evidence and validation

`research/transient_settings_evidence.py` hash-checks the executable and executes
complete native engineering setters/getters:101 acceleration inputs plus100 idle
values in each diagnosis state,402 cases total. Signed write descriptors, direct
stored/getter values, form bounds and checkbox6/0 instruction sequences are checked.
Getter programs occupy distinct addresses to avoid stale emulator code translations.
Every serial call is intercepted; no entrypoint, GUI, import or OS call executes.

Go tests compare all402 staged values and unrelated-field preservation. Representative
signed boundaries, near-zero values, native6% and upper limits exercise complete
plans and exact readback. HTTP/demo tests stage both values, confirm no action during
review, verify original backups and negative-byte readback, and restore the baseline.
Physical transient behaviour remains on the consolidated vehicle checklist.

## Petrol after cut-off

Configuration → Transient response → Edit transient response includes “Petrol
after cut-off”, with a single On/Off checkbox and an injection count shown when
On. The actual available scalar106 must match the complete file's
`Emulazione.Prt0012`; a saved default does not establish ECU support. Other
transient controls remain usable if106 is unavailable. Unknown profiles retain
the ordinary compatibility gates, including both master-diagnosis states.

AEB's design-time Italian caption says “Tempo benzina”, but this is replaced at
runtime. Translation binding44659c..4465d1 assigns LANG_MAIN1033 to the label:
`LABELNUMINJRIENTROBENZCUTOFF` / “Injections for petrol switch-back”. Binding4465f8
assigns1034 / “Cut-off petrol switch-back transition” to the checkbox. Thus the
ordinary setting is presented as an injection count, not a guessed time unit.
The numeric handler48861c and checkbox488588 both use engineering enum106.
The ordinary getter and setter preserve the unsigned byte directly.

The numeric widget has precision1 and maximum255. Turning On starts at1;
turning Off writes0. An unchanged enabled input preserves an existing custom
count. Explicit counts require the feature to be enabled and lie in1..255.
No-op drafts preserve the exact original file. Review shows Off,1 injection or
N injections; axis tables, other transient controls and all unrelated settings
remain intact unless separately selected. The existing complete backup/load/
readback workflow applies without a new engine-stop software gate.

`transient_settings_evidence.py --cutoff` retains the original402 acceleration/
idle cases unchanged and adds512 complete enum106 setter/getter cases over both
diagnosis states, including128..255. The artifact `cutoff_petrol_evidence.json`
records the translated units, checkbox defaults, widget limits, instruction
bindings and routine fingerprints. All serial calls are intercepted; no UI,
entrypoint, imports or OS code executes. Firmware/physical behaviour is still
pending validation and no duration is inferred from the count.

Go tests compare all512 new values, preserve sibling fields, and exercise full
plans/readback at unsigned boundaries. Missing, stale and malformed reads are
checked independently. HTTP/demo tests cover combined transient edits, native
On default, custom255 count, Off, named review, staging without writes, automatic
original backup and return to baseline. Visual review checks the compact editor.

## Further recovery

Additional transient tables remain separate increments. Other protocol branches can scale106 differently and are
not covered by the ordinary-profile editor.

## Mazda leaning

The Transient response card includes a single numeric Mazda leaning field when
scalar22 is actually available. AEB's manual p.24 describes compensation for
certain Mazda petrol ECUs changing from sequential to paired injection during
acceleration. The setting is retained as a plain native level; neither a percent
nor a time unit is established by the installed control or engineering dispatch.

`EditSmagrimento` has whole-number precision and maximum50. Constructor4344d1
binds it to engineering enum22; refresh44d78d..44d7ae reads that same enum.
The shared Enter handler44dd4c uses509760 and then507eac. File field
`MappaCoefficientiK.SmagrimentoExtra` is unsigned scalar22. Its engineering
setter/getter preserve the byte directly. New edits accept0..50; unchanged
custom byte values are preserved. No separate toggle or speculative dependency
is introduced. The original refresh has a special panel-hiding case for ECU0x5d;
that model is outside the ordinary0x38 profile supported here.

`research/mazda_leaning_evidence.py` hash-checks the installed EXE and executes
1,536 complete setter/getter cases: all256 raw byte values across the three
verified MAP modes and two diagnosis states. It checks the constructor/refresh
bindings, DFM bounds and translated label474. All transport is intercepted; no
GUI, OS, entrypoint or vehicle behaviour executes. Retained fingerprints and
compact cases are in `mazda_leaning_evidence.json`.

Go tests compare all cases, preserve custom no-ops and unrelated fields, exercise
representative single22 write plans and complete readback on all six profiles,
reject stale/malformed replies and check independent availability. HTTP/demo
tests combine the available transient controls, review without writing, load with an
automatic complete backup, verify the result and restore the original file.
The visual pass checked invalid-input rejection, named numeric review and a
successful simulated load. Physical validation remains pending; successful
readback does not establish the correct level for a particular vehicle.

## Cut-off return correction

The Transient response editor also exposes Cut-off return correction (percent)
and Cut-off correction injections. These are separate from the petrol switch-back
count106. Both controls are numeric; no speculative On/Off or reset dependency is
added. Each requires its actual scalar reply to match the complete configuration.
Missing136 or137 omits only that control; malformed or stale evidence is rejected.

`EditSmagrRientroCutoff` is bound to engineering enum136 by4345df..4345ef;
`EditNumeroIniettateSmagr` is bound to137 by4345f1..434601. Both use the common
Enter handler44dd4c. The percentage widget has precision1, explicit percent unit
and−100..100 bounds. Setter509760 adds100 before truncating to unsigned scalar136;
getter507eac subtracts100. File field: `Emulazione.SmagrimentoRientroCutoff`.
The injection count is an unsigned direct byte at137, field
`Emulazione.NumeroIniettateSmagrimento`, with whole-number UI maximum254.
Translations333/334 identify exit-cutoff leaning and its number of injections.
Saved unchanged custom byte values remain exact, including percentage values above
100 or count255; new edits follow the editor bounds.

These controls are hidden in the design-time DFM and their visibility is managed
by runtime product configuration. That visibility does not establish firmware
availability. Prado View uses the established ordinary0x38 profile and complete
matching live record evidence; file views show stored supported-profile values.
No support is inferred from default file entries alone.

`research/cutoff_leaning_evidence.py` hash-checks the installed executable and
executes3,072 full setter/getter cases over all256 raw byte values for both
records on all six ordinary MAP/diagnosis profiles. All transport calls are
intercepted; no UI, OS or vehicle operation executes. The retained compact artifact
is `cutoff_leaning_evidence.json`. Go tests compare every native conversion, check
custom no-ops and independent/stale availability, and exercise combined plans with
complete readback and untouched settings across all six profiles. HTTP/demo tests
cover named review, mixed transient drafts without writes, original backups,
simulated loading and return to baseline. Transport-owner tests check the complete
backup before any write,136/137 ordering before date finalization, actual encoded
bytes and rejection of corrupted full readback. Physical behaviour remains pending in
the consolidated checklist.
