# Monofuel, priming and starting-filter investigation

GasScope now implements the fourth changeover choice and all ten starting
parameters in the existing Gas changeover editor. Named review, original backup,
fresh comparison, acknowledgement checks and complete raw readback use the
existing restore owner. The ordinary profile includes the audited Flag1 bit0x100.
This is offline-validated functionality; physical starting behaviour remains
unvalidated. OBD is outside scope.

## Mode and navigation

The configuration form declares three changeover items. Its runtime list builder
43f328..43f37e additionally appends the literal **Monofuel**. In the primary
ComboCambioKeyPress450f90 write path, a selection of3 enters the special branch.
The informational dialog does not gate the subsequent write: either modelled
reply produces Flag1 mask0x100 through the real setter500058/enum0. It preserves
record16, the cached prior RPM and all parameter values. It is therefore distinct
from ordinary Start on gas, which stores record16 as zero.

Selecting any ordinary item0/1/2 from Monofuel runs the existing native503a10
speed/cache behaviour and clears mask0x100. The original helper's1600rpm fallback
still applies when neither current nor cached speed supplies a value. Read-only
and non-Enter paths are inert. All4608 tested transitions preserve other flags;
only3/16 and the official-state update53 can be submitted. Mode3 never writes16.
The harness stops at451072 before shared UI refresh; it does not execute the
entire main form event.

`RadioMonofuelClick`47b4c0..47b4f3 performs **no ECU write**. Tag0 shows
PanelMonofuel and hides PanelMonofuel2; tag1 does the opposite. Tag2 hides both.
These are local stand-alone/filter views, not a persisted two-mode selector.
A GasScope implementation must not invent a filter activation bit from them.

The remaining panel routing is retained in `monofuel_panel_evidence.json`.
The loader at433615..433629 resolves **_GetPersData** to slotb5d240; an earlier
research note incorrectly called that slot GetKeyPass. The latter uses a different
slot. Real DLL _GetPersData4017e4 and substring422944 execute in a separate
emulator. Its runtime personalization buffer is explicitly synthetic; DLL startup
and actual credentials/login are never executed. Sixteen refresh contexts show
that a matching product exposes the panel/radios according to Flag1 bit0x100;
a mismatch leaves previous visibility unchanged. Twenty-four after-mode contexts
execute the real application role/substring predicate with synthetic role/suffix
combinations; role2 plus the mode flag exposes the panels in this audit.

These are application product/access gates, not a recovered ECU194 capability
bit. GasScope uses supported configuration identity/profile plus fresh matching
flags, sensor selection, timer121=2560 and all parameter reads for entry/editing.
It does not recreate AEB's personalization UI. Missing data is not a live default;
stale or malformed data blocks changes. An active mode may be left when optional
parameters are unavailable, provided its flags/clock remain established.

## Ten parameter controls

| Native input | Record/index | Complete-file key | Declared input domain |
| --- | --- | --- | --- |
| EditCicchetto | scalar110 byte | Accensione-Cambio.TempoCicchetto | Priming0..4.8s, step0.02s |
| EditIniettateMinMonofuel | vector105 word0 | Accensione-Cambio.Prt00130 | Minimum injection count0..65535 |
| EditIniettateMaxMonofuel | vector105 word1 | Accensione-Cambio.Prt00131 | Maximum injection count0..65535 |
| EditTempoMinMonofuel | vector105 word2 | Accensione-Cambio.Prt00132 | Minimum injection time0..40ms, step0.01ms |
| EditTempoMaxMonofuel | vector105 word3 | Accensione-Cambio.Prt00133 | Maximum injection time0..40ms, step0.01ms |
| EditTempMinMonofuel | vector104 byte0 | Accensione-Cambio.Prt00120 | Minimum water temperature−40..120°C |
| EditTempMaxMonofuel | vector104 byte1 | Accensione-Cambio.Prt00121 | Maximum water temperature−40..120°C |
| EditGiriFiltro | scalar48 word | Accensione-Cambio.Prt0014 | Starting extra-injection filter RPM limit0..8000 |
| EditTempoFiltro | scalar98 word | Accensione-Cambio.Prt0015 | Starting petrol-injection filter time0..50ms, step0.01ms |
| EditAttivitaFiltro | scalar108 byte | Accensione-Cambio.Prt0016 | Starting filter activity0..10s |

The numeric constructor bindings4348af..434951 are checked against the original
machine bytes. Numeric controls use the common44dd4c Enter handler; the two
water-temperature inputs use dedicated476e40 and native505a38/505a08 with Tag0/1.
All unrelated vector siblings remain unchanged. Only the selected parameter and
native official-state update can be submitted. No direct finalisation occurs in
these parameter handlers. The table records declared widget bounds; it does not
assert that every outer product/role path preserves those bounds.

Priming stores seconds×50 directly. Injection-count105 words, RPM48 and activity
seconds108 are identity conversions. Both injection-time105 words and filter
scalar98 use the established2560 timer scale:2.56µs per stored tick, with the
native inverse rounding. A request of50ms for98 stores19531 ticks and its raw
engineering readback is49.99936ms before widget presentation. The editor preserves unchanged displayed values with their exact original raw
encoding and previews temperature quantisation.

The temperature labels in the original panel say **Temperatura acqua** (water
temperature). Their codec nevertheless uses the selected **gas-family** native
curve4f65c0/4f6454, not the reducer-family4f6364/4f61f8 used by advanced241 heating.
The evidence populates both curve families and checks all21 gas/reducer
selections, proving independence from reducer selection. A zero-degree request
must encode a nonzero ADC value and the sweep must produce a varying curve;
an uninitialised all-zero table cannot pass. Integer readback follows native
truncation. This identifies the codec; it does not reassign a physical sensor.
The panel's generic injection-time labels do not identify petrol versus gas,
so those standalone timing limits should keep the generic name.

## Native and captured proof

`monofuel_evidence.py` checks4608 mode write paths and28026 parameter edits:
241 priming values,8010 count/time105 values,13013 starting-filter values and6762
temperature cases. Radio navigation and the priming flag-based visibility slice
are checked separately. Numeric/combo widgets, resource/dialog/UI boundaries
are explicit models. Actual helpers and conversions execute; all transport is
intercepted. No native application entrypoint, OS or serial operation runs.

`audit_monofuel_profiles.py` executes complete synthetic native core file load,
read and write in192 combinations of MAP mode, sensitivity, diagnosis/petrol flags, valve
preactivation and Monofuel. Flag3/4 and factory metadata stay fixed. Each has395 read descriptors,1784 file bindings and774 write
layouts; only vector3 values differ. The independent component audit covers48
MAP/sensitivity/diagnosis/valve/Monofuel contexts. All553 default encode/decode
entries agree and none reads the flag words. Factory metadata and module0 stay
fixed. Other injection strategies/modules/firmware are not established by these
checks. Four independent trace subprocesses can run concurrently to avoid
serialising the audit.

The retained official November9 transactions contain positive checksum-valid
reads for3,48,98,104,105,108,110 and121 with the expected4/2/2/2/8/1/1/2-byte
shapes. The clock matches the established2560 timebase.
The observed Monofuel flag is clear. `monofuel_capture_evidence.json` retains only
requests, times, status, shape, hashes and that derived mode flag; private
payloads remain outside the research report. Successful reads do not establish
new write acceptance or physical operation.

`TestMonofuelParameterEvidenceUsesExistingCodecs` independently compares all
reported parameter cases with the existing Go timer and selected-curve codecs.
Production tests additionally cover mode projection, compound staging, named
comparison, missing/stale/malformed reads and exact raw/no-op preservation.

## Separate maintenance action

ButtonPartenzeClick47bef0 starts by writing **byte78=0**. Its label resets used
starts; this is not the editable emergency-start allowance213. The bounded write
phase is executed through47bf1a, stopping before label formatting, and emits
only78. The counter has no complete-file field. A future implementation needs a
separate explicit maintenance action, a fresh before/readback count and a recorded
result; it must never become a side effect of configuration loading. Neither that
action nor its full UI event is implemented here.

## Implemented offline workflow

- Four changeover choices, preserving16 on Monofuel entry and keeping ordinary
  Start on gas separate. Ordinary departure accepts its explicit speed, using
  the established1600rpm UI fallback when the stored speed is zero.
- Priming plus two collapsible task groups; the native radios are navigation,
  represented by disclosures rather than a fictitious saved mode.
- All ten engineering-unit inputs, independent native domains, unchanged raw
  preservation and vector-sibling preservation. No unproven min/max coupling.
- Named comparison, original backup, repeated live eligibility after backup,
  per-write ACK/readback, finalization and complete post-reconnect verification.
  Requested mode/active-parameter differences cannot be silently skipped as
  unavailable while other differences load.
- Simulated owner tests reject clock/sibling races before writes, failed ACK and
  unrelated final-readback corruption. API/demo tests stage without writes,
  load and return the original backup. Visual checks cover editor and review.

Used-start counter78 remains a separate maintenance increment. Physical Monofuel
mode/starting and all parameter writes need the consolidated vehicle checks on an
appropriate configuration; positive reads alone do not prove physical behaviour.

Reproduce from the Go module directory:

```sh
python research/monofuel_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/monofuel.json
python research/audit_monofuel_profiles.py /path/to/__out_release_S.exe \
  --baseline /path/to/synthetic-ordinary.ini --output-dir /tmp/monofuel-core
python research/component_defaults.py /path/to/__out_release_S.exe \
  research/autocal_defaults_evidence.json --monofuel-profile-audit \
  --output /tmp/monofuel-components.json
python research/monofuel_capture_evidence.py /path/to/private-transactions.jsonl \
  --output /tmp/monofuel-capture.json
python research/monofuel_panel_evidence.py /path/to/__out_release_S.exe \
  --dll /path/to/Resources.dll --output /tmp/monofuel-panels.json
go test ./internal/config ./internal/acquisition ./internal/gui -run TestMonofuel
```
