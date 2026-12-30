# Petrol operation at idle and high RPM

Configuration → Setup → **Petrol operation** edits the ordinary file-backed idle
and high-RPM modes, RPM limits, injection threshold and contribution time. The
card shows only fields used by the selected mode. Mode changes stage AEB's
coupled defaults for named review, original backup and verified loading.
Opening, editing, cancelling and reviewing perform no ECU writes.
OBD remains outside scope. No vehicle operation was performed.

## Recovered records

| Setting | Legacy record | Saved field | Encoding |
| --- | --- | --- | --- |
| Contribution enabled | 3, second word | `Generale.Flag2` | Mask `0x80` |
| Petrol idle mode | 3, second word | `Generale.Flag2` | Mask `0x100` |
| Idle RPM threshold | 161, index0 | `Sez0004.Prt00000` | Unsigned word, rpm |
| High RPM threshold | 161, index1 | `Sez0004.Prt00001` | Unsigned word, rpm |
| Upper RPM threshold | 100, scalar | `Sez0004.Prt0003` | Unsigned word, rpm |
| Injection-time limits | 160, indices0–3 | `Sez0004.Prt00010`–`Prt00013` | Four unsigned words; each tick is0.00256ms with the fitted2560 timebase |

The native file schema establishes these field bindings and vector shapes.
Native indexed setters/getters independently establish the engineering units.
The saved file stores ticks, not displayed milliseconds. Conversion was executed
at all3001 hundredth-ms inputs from0 through30 for all four indices; RPM conversion
was checked at eleven boundary/representative values for each of the three fields.
These are codec tests, not permission to expose all word values in the UI.

The physical capture contains successful checksum-valid reads of100 (two bytes),
160 (eight bytes) and161 (four bytes). The public capture artifact retains only
request, time, length and payload hash. Actual vehicle settings remain private.
Read availability does not establish firmware acceptance of new mode writes.

## Native mode selection resets

`RadioGasClick` starts at474c38. Its three sender tags submit these changes:

| Idle selection | Flag2 mask0x100 | Record161 index0 |
| --- | --- | ---: |
| Gas | Clear | 0rpm |
| Return (`RadioRientro`) | Clear | 1100rpm |
| Petrol | Set | 1100rpm |

The handler preserves the high-RPM threshold and all four time limits.
Return-mode delay is a separate, non-file-backed extension described below.

`RadioGasAltiGiriClick` starts at474d98. Its three tags submit:

| High-RPM selection | Flag2 mask0x80 | Record161 index1 | Record160 index1 | Record160 index3 | Record100 |
| --- | --- | ---: | ---: | ---: | ---: |
| Gas | Clear | 8500rpm | 0ticks | 11719ticks (about30ms) | 9000rpm |
| Petrol | Clear | 4500rpm | 0ticks | 5859ticks (about15ms) | 9000rpm |
| Contribution | Set | 4500rpm | 781ticks (about2ms) | 5859ticks (about15ms) | 9000rpm |

Time indices0 and2 and the idle threshold are preserved. Both handlers also clear
the native official-state cache and issue the record53 official-state update.
A selector therefore cannot safely be implemented as a flag-only edit. The
staged review must show its dependent changes; unchanged/custom values should
not be reset merely by opening or saving an editor.

The retained emulator executes the native write branches through their numeric
and flag setters, stopping before widget refresh. UI calls and high-handler
exception-frame setup are intercepted. It checks1152 branches across all three
MAP modes, both sensitivity states, all four fuel-state combinations and eight
diagnosis/contribution/idle Flag2 combinations. It verifies the exact transport
calls, official-state update and untouched sibling values. This is deliberately
not described as execution of the complete UI handlers.

## How AEB recognises existing modes

The native refresh slice45c6a8–45c7a2 was executed with modelled integer widget
getters and radio setters, while the native bool getters execute normally.
Its800 checked combinations establish:

* Idle is Petrol only when mask0x100 is set and the displayed RPM is nonzero.
  It is Gas when the bit is clear and RPM is zero. Other combinations select
  Return, including a set bit with a zero threshold.
* High RPM is Contribution whenever mask0x80 is set. Otherwise it is Gas only
  when the integer RPM display is at least8500 and the integer index3 time
  display is at least30; all other combinations select Petrol.

The high-RPM Gas classification uses thresholds, not exact equality to default
values. Contribution takes precedence over those limits. The initial investigation models integer display getters. The follow-up
`petrol_controls_evidence.py` executes the real numeric setter through its stored
value assignment, stopping before string/widget operations, then the real
integer getter, for all65536 timing words. The display rounds to0.01ms; its
integer getter adds0.5 and truncates. Word11522 is the first value classed as30.
Prado View uses this verified word boundary; testing engineering time against30ms
would misclassify custom values near it.

## Complete-file compatibility

`audit_petrol_mode_profiles.py` compares complete native core load/read/write
traces for48 combinations: three MAP modes, both extra-injection sensitivity
states and all eight diagnosis/contribution/idle Flag2 states. All395 read
descriptors,1784 bindings and774 write-call layouts agree. Only record3's flag
values differ. Read transports preserve seeded data; this proves serializer
compatibility, not firmware acceptance of mode changes.

`component_defaults.py --petrol-profile-audit` independently executes the553
component encode/decode entries in all48 contexts. Every result matches the
previously established MAP baseline, with no observed flag-word reads. The
complete core and component evidence is retained in compact profile reports;
the much larger synthetic traces remain temporary research artifacts.

The production profile gate therefore now accepts exactly1/9/129/137/257/265/385/393.
Bit0 remains required, and every unrelated bit is rejected. Complete Go reads
are compared across all48 profiles and all four live fuel-state combinations:
only the two saved flag words change. A same-file comparison stays empty.

The native diagnosis handler and setter were also checked across all four
petrol-mode combinations and four legacy product variants (32 transitions).
Go tests compare ordinary detection/response resets with that native evidence,
apply the planned payloads, and verify complete readback with mode bits intact.
Injector preset execution retains its original two Flag2 states; reading a new
profile does not establish preset reset behaviour there.

Restore comparison now permits recovered mode bits when fresh current settings
and the appropriate capability establish support. Combined diagnosis/mode changes
also retain existing diagnosis validation. Unrelated flags remain blocked.

## Capability-aware editor

Native ordinary-profile controls require feature version21≥2 or fresh194 byte16
mask1 for idle/standard high-RPM modes, mask2 for contribution. Feature version
is separate from wire-protocol version. Native514afb binds21 to cache20e0;
507118 reads it. Forty native gate combinations are checked against Go. The
capture contains a checksum-valid one-byte21 reply and30-byte194 reply;
`petrol_controls_capture_evidence.json` retains minimal lengths/times/hashes.

Complete reads now query21 separately, include it in progress/raw evidence and
validate its exact one-byte shape. No version default is serialized as a file
setting. Unknown capability data does not become support through file defaults.
Files can be staged offline; ECU comparison checks fresh capabilities.

Idle RPM uses AEB's0..2000 whole-RPM input; high/upper RPM use100..9000. Threshold
accepts0..30ms in0.01ms steps; contribution accepts0.5..30ms. Constructor434603
independently binds the upper-RPM input to scalar100. Both timing inputs use
native indexed160 conversion; Go matches all3001 retained hundredth-ms requests.
No-op edits preserve original custom words, including values outside input limits.
Changing a mode applies the native defaults; explicit active edits can customize
them. Inactive edits are rejected. Time indices0/2 and unrelated flags survive.

The strict GUI endpoint only transforms a draft. Demo API tests cover review,
loading, the original backup and restoration. Serial-owner tests cover original
backup-before-write, a post-backup sibling race and corrupted untouched-word
readback, using the variable-length eight-byte timing frame. The existing owner
handles finalization, reconnect, identity and complete file/raw verification.
Browser checks verify conditional fields, no-op review state, readable comparison
and successful demo loading. Physical mode operation remains unvalidated.

## Remaining extensions

`StreamDati.TimeDelayOnIdleForSwitchBackToGas` is a TAebNumber at record445,
mask255, formula coefficients1/0/0/10,0.1s precision and20s maximum. It has no
FileSection/FileKeyName and appears in neither serialized schema. Native507e88
requires available194 byte19 mask64, independently of21. The retained capture
has no445 read and its194 byte19 does not advertise this delay. Legacy
protocol0 in Prado View does not address the extended record. Other-profile
firmware support and separate persistence/backup still need evidence
before exposing its write. No file key was invented.

The [extension routing audit](petrol-extensions.md) now establishes the inverted
Flag2 mask0x2000 checkbox and its dependent Gas-radio callback, with real VCL
SetChecked/Click execution. It also resolves the two timing-input access gates
and the minimum-gas-time option's Flag3 mask0x8000/capability/hidden refresh.
Partial-off complete-file compatibility and the compound checkbox editor are now
implemented; see [Partial petrol](partial-petrol.md). Additional timing-input
semantics and remaining product paths still need investigation. Their special flag contexts remain outside the
audited ordinary profile. The original eleven controls and the partial-petrol checkbox are implemented
offline; the entire TabBenzina is not yet complete. The consolidated checklist retains physical
validation and these extensions.

## Reproduce

Using the same hash-checked EXE as the other research tools:

```sh
python research/petrol_modes_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/petrol_modes_evidence.json

python research/component_defaults.py /path/to/__out_release_S.exe \
  research/autocal_defaults_evidence.json --petrol-profile-audit \
  --output /tmp/petrol_components.json

python research/master_diagnosis_evidence.py /path/to/__out_release_S.exe \
  /path/to/Resources.dll --petrol-profile-audit \
  --output /tmp/petrol_diagnosis.json
```

The additional control-gate/widget investigation runs as:

```sh
python research/petrol_controls_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/petrol_controls.json
```

Requires Unicorn2.1.4 and Capstone5.0.9. All external and transport calls are
intercepted; unexpected calls fail. No entrypoint, imports, real UI, OS or serial
operations execute. The compact report retains native byte fingerprints,
representative branch results, complete classification cases, one shared timing
table and matching fingerprints for every timing index. All1152 branch assertions
are rerun rather than inferred from the representative report rows.

For the complete core audit, generate a synthetic baseline with
`make_restore_fixture.py`, then create48 INI copies differing only in
`Generale.Flag1` (9344,1152,1168,9856,1664,1680) and `Generale.Flag2`
(1,9,129,137,257,265,385,393). Execute `trace_native_restore.py EXE INI
--map-profile-audit --output TRACE` for each. Pass all48 trace paths to
`audit_petrol_mode_profiles.py --output REPORT`; it checks every trace, including
exact profile coverage, and independently compares the retained component audit
with the earlier component baseline. Use synthetic inputs rather than a saved
vehicle file.
