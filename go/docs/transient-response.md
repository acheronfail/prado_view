# Transient response settings

Configuration → Transient response exposes acceleration response and idle-entry
leaning through the shared draft/review/backup/load/readback workflow. Neither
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
It checks fresh profile3 and exact116/180 bytes against the assembled configuration;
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

## Further recovery

The petrol-on-return-from-cutoff checkbox488588 writes enum106 (file
`Emulazione.Prt0012`): enable starts at1, disable writes0; its numeric widget allows
up to255. The ordinary branch truncates directly, but its Italian caption describes
time while the internal name describes injection count. Confirm the actual displayed
unit and firmware semantics before offering a duration/count field. Other protocol
branches use different scaling and are not covered here. Mazda-specific leaning,
cutoff leaning and additional transient tables remain separate increments.
