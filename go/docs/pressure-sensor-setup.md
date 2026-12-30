# Pressure sensor setup

Configuration → Gas pressure displays the preset matched by the stored
calibration pair and offers AEB013, AEB025 and AEB5P5 through a staged editor.
These are the installed AEB edition's choices, not detection of physical hardware.
Unknown pairs display Custom. Selecting Custom reveals offset/slope inputs;
MAP calibration offers Standard or Custom in the same editor.
Editing retains the audited three MAP modes, Flag2=129/137 and the21 known
ordinary temperature selectors; other profiles keep measured readback only.
All edits use the existing reviewed full-file loader, original automatic backup,
fresh source checks, finalisation/reconnect and complete readback. Vehicle
validation remains pending.

## Native routing and product gate

`ComboSensorePressioneKeyPress`471274 requires Enter and an editable control. Its
real503860 setter updates signed calibration words in vector120, and500058 updates
Flag1. The reducer migration503b50 and finalisation4fd5ac are explicit boundaries
in the new outer-handler harness. The existing210 native sensor transitions and
canonical sensor migration cover the reducer dependency separately.

| Preset | Differential offset | Differential slope | Reducer selector |
| --- | ---: | ---: | ---: |
| AEB013 | −108 | 542 | 0 |
| AEB025 | 35 | 826 | 0 |
| AEB5P5 | 30 | 1152 | 0 |
| Valtek Type 97 | 125 | 750 | 2 |
| AEB030 | 556 | 2222 | 0 |
| SENSATA 7 bar | −937 | 2875 | 5 |
| SENSATA 3 bar | 0 | 1000 | 5 |

The first three are offered by this installed edition. The remaining native
branches have arithmetic/serialization evidence but are not exposed as choices.
Native45216d..4523d7 builds the list using personalisation lookups. Independently
executed installed Resources.dll lookups from `level_sensor_choices_evidence.json`
return false with subclient0. The resulting list is AEB013/AEB025/AEB5P5; an
independent custom-input flag can append Custom. Other personalisations add
Sensata or remove AEB013. Merely finding seven handler branches does not establish
seven available dropdown choices. The new harness executes the installed branch
with Custom both enabled and disabled and binds to the original DLL evidence.

Every accepted pressure-preset branch also resets external MAP offset/slope to
100/500, preserving internal MAP calibration. AEB013 selects Flag1 mode0x10;
the others select0x2000, preserving unrelated bits and all Flag2. This differs
from the MAP-presence checkbox, which chooses0x10 for any non35/826 pair. Do not
normalise the pressure-selector result using the checkbox's rule.

The preset calls the reducer migration even if its selector is unchanged.
Prado View preserves same-preset drafts byte-for-byte and preserves unchanged-curve
values rather than re-quantising them. A genuine curve change uses the existing
engineering-preserving migration, including component temperatures and untouched
bank corrections. Gas selector bits, injector identity, engine setup, pressure
correction tables and unrelated data remain unchanged.

The MAP combo471b30 separately resets external offset/slope to100/500 for Standard;
Custom enables numeric inputs without changing those words. Other indices have no
calibration writes. The staged editor now supports Standard and custom numeric
values. As in AEB, the MAP selector is disabled while AEB013 is selected.

## Serialization and restore

`audit_pressure_sensor_profiles.py` generates seven synthetic native core traces
with the corresponding reducer selectors and pressure modes. All retain395 read
descriptors,1784 bindings and774 write layouts. Values vary as expected; layouts
match. `component_defaults.py --pressure-profile-audit` checks553 module0 default
conversions in seven calibration contexts with the default temperature curve held
fixed. Memory hooks observe no reads of flags or the six pressure words. Selected
reducer-curve conversions remain covered by the existing sensor migration model.
No new general firmware, module or strategy profile is admitted.

A complete saved-file load restores its supplied calibration/mode rather than
re-running the selector. Returning an original custom-calibration backup therefore
preserves its original mode too. When calibration changes between a known preset
and a supported saved configuration, the complete loader accepts either audited
MAP mode, with fresh source calibration and valid sensor profiles. Flag-only MAP
changes retain their existing checkbox validation; arbitrary other flags remain
rejected. Raw six-word payload readback independently verifies the transaction.

Config tests compare all seven native preset constants and staged dependencies,
exercise all21 ordinary source temperature selectors, preserve no-ops/unrelated
fields and round-trip original backups. HTTP/demo tests cover the installed
choices and malformed requests. Serial-owner tests cover a preset's reducer reset
and hidden pre-injection conversion, original backup/return, a calibration race,
bad ACK and final calibration corruption. The UI review names the pressure and
temperature sensors and folds raw calibration values into an expandable section.

## Reproduce

Use the isolated research Python environment with Unicorn/Capstone:

```sh
python research/pressure_sensor_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/pressure-sensor.json
python research/audit_pressure_sensor_profiles.py /path/to/__out_release_S.exe \
  --output /tmp/pressure-profiles.json
python research/component_defaults.py /path/to/__out_release_S.exe \
  research/autocal_defaults_evidence.json --pressure-profile-audit \
  --output /tmp/pressure-components.json
```

Every native serial operation is intercepted. No application/DLL entrypoint,
window, import, OS operation or real serial access runs. See the consolidated
vehicle checklist for actual ECU validation.

## Custom pressure and MAP calibration

`EditOffsetKeyPress`454cb4 obtains the numeric widget's integer value and passes
its Tag to503860, then reads it back for display and finalises. Tags2/3 are
external MAP offset/slope;4/5 are differential offset/slope. Tags0/1/internal MAP
remain untouched. Each accepted edit clears the manufacturer-configuration marker;
it does not change flags, sensor curves, axes, trims or injector setup.

`pressure_calibration_evidence.py` executes the numeric setter through its stored
double, the actual integer getter8c1a5c, and48 complete indexed-handler cases.
All13,004 integer inputs in the installed DFM domains are checked: offsets−2000..2000,
MAP slope0..2000 and pressure slope0..3000, with unit steps. Missing DFM MinValue
is interpreted as zero; the audit does not claim unexecuted widget error dialogs.
The getter truncates(value+0.5), so a newly entered negative integer stores one
unit higher. Prado View previews that stored value, rejects out-of-range/fractional
requests and preserves untouched values exactly. Requests encoding the existing
word produce no write. An unchanged out-of-range saved value can be retained
while another field is edited; a new request must satisfy the editor bounds.

Custom is not a separately stored sensor ID. Revealing custom inputs alone does
not mutate configuration or reset MAP values; only explicit numeric edits and
Standard selection stage changes. A preset change still performs its existing
coupled reset first. Selecting Standard stages100/500; selecting Custom alone
only reveals fields. A saved100/500 pair therefore reopens as Standard. AEB's
optional Custom list item has an application-string gate; Prado View's file-backed
numeric editor does not claim a newly discovered ECU capability or command.
Connected use requires the same audited profile and a complete matching positive
vector120 as preset editing, and the full loader rechecks it after backup.

The shared review identifies pressure and MAP calibration separately, includes
custom values with units, and retains raw words in an expandable section. Go and
frontend previews both compare every native numeric case. Config tests verify
siblings/no-ops/bounds and full-vector load/return. Owner and HTTP/demo tests
verify original backups, no writes during drafting, unchanged internal MAP,
flags and temperature selection, post-backup races, bad ACK and corrupted final
readback. Physical pressure accuracy remains a separate vehicle check.

Reproduce the new arithmetic/handler evidence with:

```sh
python research/pressure_calibration_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/pressure-calibration.json
```
