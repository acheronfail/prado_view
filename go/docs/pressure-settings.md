# Differential pressure settings

This increment exposes the ordinary MODELLO_2568D signed-word pressure curve,
with normalized Flag1 0x2480 and Flag2 0x89. Other profiles and byte corrections
remain excluded. No serial connection is needed for the offline evidence.

AEB's `EditBassaPressioneKeyPress` handler at47b524 rebuilds the entire15-point
curve when low pressure changes. It retains working pressure from axis index11.
`EditBassaPressione` has precision0.005 bar; constructor434c00 installs limits
from object2770/2778, initialized to0.4/2.0 by the native defaults. GasScope also
requires low<working and a strictly increasing resulting stored axis.

For low pressure L and working pressure N (bar), the native upper endpoint is
`U = (N - 0.95) * 1.176470588235294 + 1.1`. Indices0/11/14 are L/N/U;
intermediate points use linear interpolation on each side of index11. Each
correction is `(1 - sqrt(P/N))*125` percent, clipped to±99.9 percent.
Setter506394 truncates P×1000 to record123 unsigned words. Setter50622c truncates
correction×100 to record124 signed words. Corrections use the unquantized P,
not the stored millibar axis. Do not round or recompute from the truncated axis.
The scalar low threshold is therefore not an independent ECU parameter.

Saved fields are `PressioneDifferenziale.RifPressDiff0..14` and
`CoeffPressDiff0..14`. Complete-file restoration already supports both whole
vectors; a staged threshold change reuses that path, including a fresh current
comparison, complete backup, restart and complete readback. Review alone never
writes. Unchanged thresholds preserve a custom curve. Working pressure is editable through the native grid-axis path described below. Individual correction values can now be
staged from the [Corrections workspace](correction-tables.md); this preserves
the axis rather than regenerating it.

Reproduce the synthetic native fixture with Unicorn2.1.4/Capstone5.0.9:

```sh
python research/pressure_settings_evidence.py /path/to/__out_release_S.exe \
  --output research/pressure_settings_evidence.json
```

Only arithmetic47b5cf..47b70c and explicitly whitelisted pure setters/helpers
execute. All serial calls are intercepted; entrypoints, GUI and imports never
execute. The EXE fingerprint and routine fingerprints are retained alongside18
synthetic cases. x87 control0x1272 explicitly selects53-bit arithmetic. Go tests
compare all15 axis and correction words with each case. This does not establish
vehicle behaviour or different sensor/profile modes. Vehicle cases are retained
in [vehicle-test-checklist.md](vehicle-test-checklist.md).

## Working pressure

AEB's grid double-click handler458f7c/458fe0 edits axis index11. Its validation
at4591c0 requires the requested bar value to lie strictly between indices10 and12;
setter506394 truncates bar×1000 into record123/index11. This changes neither the
other axis points nor any correction coefficient. GasScope additionally rejects a
stored value that collapses onto a neighbour after truncation. An unchanged input
preserves the existing raw value and the complete file.

Configuration → Gas pressure → Edit pressures stages either setting. Working
pressure is constrained by its current neighbours, with a stored-value preview
when binary floating-point truncation changes the requested millibar. A combined
edit applies working pressure first, then runs the low-threshold curve handler.
The review retains both primary pressure changes and groups the remaining curve
changes. Working-only plans write vector123; vector124 stays untouched.

`research/working_pressure_evidence.py` records941 isolated native grid cases,
including boundary rejection,27 millibar truncations and preservation of custom
coefficients. Go tests compare the complete draft against those cases, enforce
the post-truncation neighbour guard, verify combined-edit ordering and reject
stale raw capability/curve evidence. HTTP/demo tests exercise review, durable
backup and complete readback. These establish offline behaviour; vehicle
validation remains pending in the consolidated checklist.
