# Injector heating

Setup now stages the legacy heating switch, gas-temperature threshold, peak
duration and pulse period together. The threshold appears when heating is on;
pulse values remain inside a small **Pulse settings** disclosure. Changes use a
named review, original complete backup, fresh applicability checks, canonical
full-file writes, finalisation/reconnect and complete readback. Vehicle validation
remains pending. Advanced241 and valve preactivation now have separate
capability-gated editors and their own offline evidence.

## Switch and measured data

`research/heating_evidence.py` executes the native checkbox479dbc, flag helpers
and453868 refresh. All768 combinations preserve unrelated flags,219/231 entries
and inactive settings. Flag3 bit64 is the only switch change;192 contains Flag3/4.
The init guard suppresses changes and peer checkbox synchronisation56eaa4 does not
recursively write. Capability507810 requires available194 byte6 bit1.

Legacy219 contains six words (`Iniezione.Prt00070..75`). Index0 is peak duration
in microseconds; index1 is pulse period in milliseconds. Legacy231 contains four
bytes (`Iniezione.Prt00080..83`); index0 follows the selected **gas** temperature
curve. Positive optional vectors must match every saved sibling. Missing values
remain unavailable. Enabling heating resets none of these parameters.

## Numeric handlers and access-level routing

`research/heating_parameters_evidence.py` executes44dd4c through the actual
indexed50a990 setters and50905c getters, intercepting the numeric text getter and
widget display boundary. Constructor434637..43466d and DFM DataIndex values bind
the three widgets. All serial operations are intercepted, never sent.

The retained sweep covers30,231 cases across all three gas curves: every integer
−20..50°C, peak0..10,000µs and period21..25ms. Pulse conversion is identity; gas
thresholds use the native inverse curve, float32 staging and raw ADC conversion.
Every untouched219/231 sibling survives. The fresh refresh453382 truncates its
engineering result before display; Prado View uses that readback display and
previews a different stored temperature where required. Unchanged values preserve
raw bytes rather than re-encoding them through the current display number.

The earlier “brand/product bound” interpretation was incomplete. Runtime435d14
compares internal application access-level tokens through432a40/4328a0, rather
than reading ECU brand flags. The real substring predicate executes on the three
fixed token contexts: one domain is0..50°C; the other two are−20..50°C. Native
access routing4c1218/567990 also references the dynamically loaded `_GetKeyPass`,
`_GetPass` and `_GetAdPass` interfaces. No real password, login UI, application
entrypoint or access-changing operation executes in this investigation. String
copy/uppercase/concatenation are explicit modelled boundaries; full access/login
orchestration is not claimed.

The complete4533ee..4534d6 peak-visibility slice is checked in six role/software
contexts: its application role and nonzero software injector type determine
visibility. Period is declared hidden in the installed DFM. Those UI choices are
not firmware support evidence. Prado View supplies the positive-vector-backed
legacy pulse editor in its own disclosure, with the same established native
numeric domains; it does not reproduce AEB's access/login interface. The legacy
threshold uses the full established−20..50°C domain. The advanced widget's later
runtime maximum is also50°C, superseding the design-time80°C; no advanced editor
is enabled by that finding.

## Fresh applicability and transaction

Legacy pulse editing requires ordinary supported sensor/profile data, available
heating capability and a clear advanced-heating capability194 byte10 mask02.
The shared threshold editor also supports advanced firmware; it requires matching
complete231 and a calibrated current
gas-temperature value. Pulse editing requires matching complete219 plus positive
148 whose nonzero software type matches the file. File-only staging can use its
stored known fields; a live review/load independently establishes these facts.

The typed `HeatingEdit` target must equal the recomputed staged edit, excluding
only the established host metadata rules. Mixed unrelated targets are rejected.
`RestoreHeating` uses the same exclusive owner and durable backup path as other
complete loads. Applicability is checked again after backup: a disappearing
capability or changed pulse data prevents all writes. Full raw readback catches
corruption in untouched siblings. This narrow typed validation is separate from
AEB's complete saved-file loader, so original backups and injector-preset reset
files retain their established raw-field restoration semantics.

The retained fitted capture advertises ordinary heating, but neither advanced
heating nor valve preactivation. Its minimal evidence stores lengths/hashes and
derived booleans rather than private payloads. This does not classify every ECU.
Unknown contexts retain parameter readback without these legacy edits. Advanced241
now has its separate typed editor; other product workflows remain research work.

## Validation and reproduction

Config tests bind all native handler results, compare every gas-curve request,
preserve no-ops/unrelated fields, validate bounds/capabilities, check the named
review and round-trip the original backup. Serial-owner tests cover backup before
write, capability/pulse races, bad ACK, corrupt untouched pulse data and baseline
return. HTTP/demo tests cover stateless drafts, strict requests, typed comparison,
mixed-target rejection, verified load and original backup/return. Visual review
checks the compact disclosure and the resulting four-setting transaction.

```sh
python research/heating_parameters_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/heating-parameters.json
```

No native entrypoint, import, actual UI, OS or serial operation executes. Use the
[consolidated vehicle checklist](vehicle-test-checklist.md) for physical tests;
protocol verification alone does not establish thermal behaviour or suitability
of a requested pulse for the fitted injector.

The [advanced-heating investigation](advanced-injector-heating.md) now resolves
its five241 field mappings, component rounding increments, runtime peak-limit
dependency on74/121 and advanced-panel capability. Its capability-gated typed editor, native commit and backup/readback integration
are implemented offline; physical validation remains pending.
