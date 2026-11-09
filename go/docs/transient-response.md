# Transient response settings

Configuration → Transient response exposes acceleration response and idle-entry
leaning plus petrol after cut-off through the shared draft/review/backup/load/readback workflow. Neither
staging nor review writes to an ECU. No new engine-stop software gate is added.

## Acceleration response

AEB's ButtonMinusClick474400 and ButtonPlusClick474464 move the native trackbar
by−5/+5 and call engineering setter509760/enum116. Its trackbar limits are−50/+50.
On the ordinary legacy profile the setter truncates directly to a signed byte;
getter507eac returns that level unchanged. The file field is `Sez0003.Prt0003`,
scalar116. GasScope retains signed values and does not label this level as percent.

The [AEB-authored manual, p.24](https://lpgautosupplies.co.uk/wp-content/uploads/2021/03/AEB-SOFTWARE-MANUAL.pdf)
explains the response direction: minus filters sudden petrol-timing changes more,
while plus follows them faster. The GasScope stepper labels those two directions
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
It checks fresh profile3 and exact106/116/180 bytes against the assembled configuration;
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

Mazda-specific leaning, cutoff leaning and additional transient tables remain
separate increments. Other protocol branches can scale106 differently and are
not covered by the ordinary-profile editor.
