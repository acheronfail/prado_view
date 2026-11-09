# Monofuel, priming and starting-filter investigation

The protocol investigation now covers the Monofuel choice, both of its native
parameter panels and priming. Application behaviour is unchanged by this
research increment: the ordinary profile still excludes Flag1 bit0x100, and no
new engine controls are exposed. The editor and live transaction integration
remain the next implementation step. OBD is outside scope.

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

The parent panel/radio refresh also contains dynamic GetKeyPass and application
role/string routing (44f0cd..44f161 and4513bf..45149f). Those complete routing
paths have not executed in this investigation. No new194 capability bit has been
established for Monofuel. Positive reads and compatible layouts are evidence for
transport/profile compatibility, not a substitute for the remaining applicability
review or a physical starting test. No real login/access operation was attempted.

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
engineering readback is49.99936ms before widget presentation. A future editor
must preserve unchanged raw values and preview quantisation where needed.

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
This is intentionally separate from allowing the new profile in production.

## Separate maintenance action

ButtonPartenzeClick47bef0 starts by writing **byte78=0**. Its label resets used
starts; this is not the editable emergency-start allowance213. The bounded write
phase is executed through47bf1a, stopping before label formatting, and emits
only78. The counter has no complete-file field. A future implementation needs a
separate explicit maintenance action, a fresh before/readback count and a recorded
result; it must never become a side effect of configuration loading. Neither that
action nor its full UI event is implemented here.

## Implementation contract still to complete

- Resolve the remaining panel/role/product routing and establish live eligibility
  from supported identity plus positive matching flags, clock and parameter reads.
- Integrate the fourth changeover choice with mode-aware projection and editing.
  Preserve record16 on entry to Monofuel; keep ordinary Start on gas separate.
  Do not merely loosen ordinaryFlag1 while the view still mislabels that mode.
- Add all ten inputs in compact task groups within Gas changeover, preserving
  inactive/raw values. Stand-alone/filter navigation should remain local UI.
- Extend named comparison for flag transitions and parameter fields, then use the
  existing original-backup/fresh-check/complete-raw-readback owner. Existing core
  file layouts already cover the parameter records; no speculative addresses or
  generic raw write endpoint are needed.
- Test capability/data races, failed ACK, untouched sibling corruption, compound
  review and original backup return. Visually inspect the combined editor.
- Keep78 counter reset independent and add its own recorded maintenance workflow.
- Perform supported-vehicle validation from the consolidated checklist later.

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
go test ./internal/config -run TestMonofuelParameterEvidence
```
