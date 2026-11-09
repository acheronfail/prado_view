# Petrol operation at idle and high RPM

This investigation recovers AEB's mode selection and dependent resets. It does
not yet add a GasScope editor or widen production configuration compatibility.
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
Return-mode delay availability uses cached capability predicate507e88. The delay
control's complete binding and encoding still need investigation; its existence
alone does not justify exposing it.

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
values. Contribution takes precedence over those limits. The investigation
models integer display getters; it does not claim to establish their conversion
of arbitrary fractional widget values.

## Remaining work before the editor

1. Audit complete native file load/read/write and component conversion under
   the additional Flag2 profiles. Production `ordinaryFlag2` currently accepts
   only129/137; mode selection can legitimately produce1/9/257/265/385/393.
   Keep those profiles rejected until schema compatibility is established.
2. Recover remaining capability/visibility gates, the Return delay binding,
   partial-contribution behaviour and the exact purpose of each time input.
3. Add the coupled typed draft editor, named comparison, existing owner backup
   and verified restore, simulated transport tests and a simple visual pass.
4. Add mode transitions and dependent-value readback to the consolidated car
   checklist. Physical validation remains pending.

## Reproduce

Using the same hash-checked EXE as the other research tools:

```sh
python research/petrol_modes_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/petrol_modes_evidence.json
```

Requires Unicorn2.1.4 and Capstone5.0.9. All external and transport calls are
intercepted; unexpected calls fail. No entrypoint, imports, real UI, OS or serial
operations execute. The compact report retains native byte fingerprints,
representative branch results, complete classification cases, one shared timing
table and matching fingerprints for every timing index. All1152 branch assertions
are rerun rather than inferred from the representative report rows.
