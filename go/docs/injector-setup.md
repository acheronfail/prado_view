# Injector setup

Injector selection is implemented offline for the ordinary LPG MODELLO_2568D
profile: timebase2560, normalized flags2480/0089, default gas-temperature selector,
12×12 displayed map and ordinary 3/4/5/6/8-cylinder encodings. Vehicle validation
remains on [vehicle-test-checklist.md](vehicle-test-checklist.md).

## Workflow

Vehicle setup shows the gas injector name resolved from record148's software
byte. **Edit** opens AEB's 30 recovered choices. The form states that changing
injectors resets the calibration map and injector settings. Selecting the current
type is a no-op; Cancel performs no mutation. Review stages a complete file,
compares it with a fresh ECU read and lists every difference. Larger map resets
and raw settings are expandable, and View map opens Before/After/Changes.

The established complete-load flow saves a full backup, checks freshness, loads,
reconnects and verifies readback. Both hardware and software IDs are written and
verified, even though AEB's file names only the software byte. Offline candidates
can be saved as copies. A saved host label cannot override the actual type code.

Presets reset every established parameter-backed field touched by the native
workflow, including electrical/timing values and the extra stored K row. A manual
map-cell edit preserves that row; a native injector preset resets it. Prado View
retains host-only vehicle identity and notes instead of copying the factory
resource's blank/name metadata. It clears the manufacturer/official flag as AEB
does. Unsupported ECU modules remain explicit in the comparison and are not
written; any unsupported available change still blocks the complete load.

## Evidence and limits

- `injector_presets_evidence.py/.json`: three guarded, pure Resources.dll lookups;
  30 default choices, 75 parameter blocks and 12 encrypted factory resources.
  Decoded resources stay outside the repository. Entrypoints, initializers,
  imports, GUI and serial calls never execute.
- `injector_map_evidence.py/.json`: static EXE resources `INJ_DB_KMAP` and
  `XML_DB_INJ_INDEX`, with eight factory map templates and fuel compatibility.
- `trace_native_restore.py --injector-resource ... --injector-code ...`:
  native mode9/mask40, custom map helper `5512b0`, final electrical/timing handler
  `469bc3`–`469fa9`, and pressure dependency `45eb7c`–`45ec18`. Database/INI access
  and transport are modeled from extracted evidence. Native caller code handles
  −1 missing-map-cell sentinels and fallback; no assumed zero fill is used.
- `trace_injector_choices.py` and `injector_preset_matrix_evidence.json`:
  61 native traces: factory and deliberately perturbed baselines for every choice,
  plus the pressure compatibility branch. Reset values must agree across both
  baselines before `build_injector_presets.py` generates the embedded model.
  A separate canonical binding trace avoids confusing the pure helper's stack
  local with the actual software-type field. Subsequent traces keep only object
  bindings. The model and each input trace are bound by hashes.
- `check_injector_cylinders.py` / `injector_cylinders_evidence.json`: the same reset
  values and retained engine count verified for 3/5/6/8 cylinders using the
  representative type42 path, in addition to the matrix's four-cylinder baseline.

The legacy pressure case OffsetDiff−108/PendenzaDiff542 changes Flag1 to0490.
That post-load profile is not yet supported by the complete reader, so the preset
editor rejects it instead of applying the ordinary-profile reset. Missing live
flags, cylinder count, pressure coefficients, selector, injector type, axes or
stored map rows do not become measured defaults. Other fuel/capability profiles
and special encoded cylinder counts remain unavailable in this editor.

Tests cover all30 candidates through complete restore planning and simulated
readback, profile/dependency availability, numeric legacy pressure aliases,
unchanged selection, preservation of identity/notes/engine setup, map/electrical
values, draft-without-write behaviour, review/demo load and original backup.
The visual pass covers selection, compact review, map comparison and demo loading.
Real injector hardware and running-engine behaviour still require vehicle tests.

## Reproduction

Use the existing isolated Unicorn/Capstone research environment. EXE and DLL
below denote the original hash-checked binaries. Every output path must be new.

```sh
/tmp/aeb-schema-venv/bin/python go/research/injector_presets_evidence.py "$DLL" \
  --output /tmp/injector-lookups.json --resources-dir /tmp/injector-resources
python3 go/research/make_restore_fixture.py --output /tmp/injector-synthetic.ini
/tmp/aeb-schema-venv/bin/python go/research/trace_native_restore.py "$EXE" \
  /tmp/injector-synthetic.ini --injector-resource /tmp/injector-resources/resource-259.ini \
  --output /tmp/injector-bindings.json
/tmp/aeb-schema-venv/bin/python go/research/trace_native_restore.py "$EXE" \
  /tmp/injector-synthetic.ini --injector-resource /tmp/injector-resources/resource-259.ini \
  --injector-code 42 --output /tmp/injector-reference.json
/tmp/aeb-schema-venv/bin/python go/research/trace_injector_choices.py "$EXE" \
  --baseline /tmp/injector-synthetic.ini --reference-trace /tmp/injector-reference.json \
  --resources-dir /tmp/injector-resources --output-dir /tmp/injector-matrix
python3 go/research/build_injector_presets.py /tmp/injector-matrix \
  --bindings /tmp/injector-bindings.json --output /tmp/injector-model.json \
  --evidence-output /tmp/injector-matrix-evidence.json
```

The map database evidence is independently reproduced with
`injector_map_evidence.py "$EXE" --output /tmp/injector-maps.json`. The trace
harness verifies its build hash before using the checked-in database model.
