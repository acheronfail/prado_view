# Configuration schema recovery

The native file encoder is byte-exact against a complete AEB-saved file. Live
configuration export is now implemented for the guarded MODELLO_2568D legacy profile (see completion below). The following inventory records its recovery history. This inventory recovers the save/read
bindings needed to build it; it is not a production export schema.

`trace_config_schema.py` executes the researched serializer's arithmetic and
control flow inside Unicorn, without running AEB, loading its DLLs or accessing
a serial device. It intercepts every external call and rejects unknown calls.
The EXE hash and model are checked. The function entry/OS setup is bypassed;
tracing starts at `50c369` and stops at `54c1cc`, before final UI/file cleanup.
An instruction limit bounds every phase.

The three phases load the existing decoded configuration (mode1), trace native
read descriptors without replacing object data (mode2), then trace saving
(mode4). The input file supplies array shape and profile state. Therefore this
does **not** independently validate field values, defaults or transformations.
The report lists skipped helpers and limitations explicitly. It contains no
private calibration values.

Reproduce from the repository root with an isolated research Python environment:

```sh
python3 -m venv /tmp/aeb-schema-venv
/tmp/aeb-schema-venv/bin/pip install unicorn==2.1.4 capstone==5.0.9
/tmp/aeb-schema-venv/bin/python go/research/trace_config_schema.py \
  /path/to/__out_release_S.exe /path/to/decoded.ini \
  --output /tmp/config-schema.json
```

The output path must not exist. Some macOS sandboxes prevent Unicorn's JIT;
the tool needs normal local process execution in that case. No live ECU is needed.

Add `--transactions verified-transactions.jsonl` to replay legacy read replies.
That mode ignores saved field values, retaining only the two map dimensions for
shape. Negative or missing replies leave the native initialization value intact.
The report compares saved native values but includes only counts/different key
names, not their private values. It is still a stubbed research environment.

## Current evidence

`config_schema_evidence.json` records the reproduced results:

- 1,787 native save keys match the saved file, with no extra native keys.
- 389 read/helper observations, including one unresolved metadata query.
- 1,750 native fields have candidate reads by joining expanded dword offsets.
- 577 remaining keys match DFM component bindings, including the runtime
  `AutoCal_2` variant. All 2,364 saved keys are reconciled by name.

For the independently inspected calibration example, record120 (`6778`) writes
six expanded words to object offsets `1e6c..1e80`. Those offsets bind to the six
`Generale` MAP/differential offset and slope keys. The trace reproduces this join.
`Accensione-Cambio.NumeroCilindri` joins to scalar20, rather than the INI key's
spelling suggesting a wire ID. Its encoded value is not a literal cylinder count.

The final 105 keys originally appeared absent because the DFM section is `AutoCal`.
Native selector `415e7c` compares its second argument to4 (`415eaa`), chooses
ASCII `AutoCal_2` at `b5043c`, and sets dimension30 (`415eef`). Other variants use
`AutoCal` and dimension18. It calls `42f8ac` to change the section and `415f74`
to resize component arrays. For this inventory the saved section establishes the
variant; live detection of that variant still needs verification.

## Fresh-read replay and file writer

The original capture replay now matches 1,781 of the 1,787 native saved values after
initializing defaults and applying recorded reads, with no saved calibration
values loaded. There are238 successful,149 negative and2 locally unsupported extended read
observations (some queries repeat). The6 different fields are listed in
`config_wire_validation.json`; these are configuration/application metadata.
Unchanged defaults also count as matches: this is not
proof that every candidate binding is correct.

Record124's captured element probe (`097c0085 → 5302fd0b5d`) establishes a two-byte
reply for this profile. Replaying that width selects native descriptor `f77c` and
reads the15 signed-word differential coefficients. This removes the curve-value
differences; generic DLL metadata dispatch still needs separate recovery.
The original gas inverse-temperature converter `4f65c0` now executes using the
independently verified default ADC curve, resolving the unsupported102 fallback.
Native boolean writer `4fde34` consumes the low byte, rather than the whole pushed
dword. Matrix read observations now retain both row and column.

Explicit 53-bit x87 precision (`--x87-control 0x1272`) reproduces the last timing
default. For timebase2560, `20 / (2560 / 4000 * .004) + .5` followed by truncation
and increment yields7813 using double precision. The previous emulator setting
yielded7814. This is an emulation setting supported by the saved result, not an
independent measurement of the original application's startup control word.

The component catalog now retains `DefaultValue`, `OldReadFileMode`, `StoreUserValue`, value bounds,
`OnGetData` and `OnSetData`. Those matter: components can serialize engineering
values or raw values, and callbacks may bypass the ordinary serial-code path.
Do not blindly treat every DFM SerialCode as a literal request for this legacy ECU.
The native scalar134 descriptor declares a word but the capture has a one-byte
reply. The research replay widens that scalar; native variable-width handling
still needs independent verification before production use.

Go `config.Document` now preserves section/key order and writes canonical INI
without separator blank lines. Decode→ordered parse→serialize→encrypt reproduces
the complete47,797-byte AEB file exactly. The codec verifier checks this stronger
roundtrip. This proves file serialization, not fresh data collection.

## Go collection and component conversion

`config.Reader` now owns a fresh per-export query cache. It preserves full matrix
coordinates and vector/element distinctions, keeps unsupported parameters separate
from supported zero values, and only continues after the captured checksum-validated
CA/10 unsupported response. Other errors poison the read set; no retries or further
I/O occur. Every export needs a new Reader under the existing acquisition owner.
Tests exercise original request/echo/response frames across an unsupported reply,
cancellation, coordinate separation, private result buffers and fatal failures.

`config.ComponentFormat` implements native raw integer versus engineering
serialization, selected by `StoreUserValue` (constructor default true). At `8cb244`, flag121 selects `8c8ddc` plus `%g` (literal `bc6da1`),
or the direct integer writer. ConvertToUser applies the component mask and signed
byte/word interpretation before its rational formula; raw serialization preserves
the stored integer, including other bits in a shared register. Custom conversions
remain explicit errors. Component default selection, callbacks, dimensions and the
complete document assembly still need implementation before a Save action is ready.

## Go native-field assembly

`config.ReadNativeFields` now assembles all1,787 native fields. It matches both the
original captured-reply run and a separately generated synthetic native fixture
exactly:1,787 matches,0 differences,326 distinct queries (324 wire requests and2
locally unavailable extended records). The public fixture contains synthetic
payloads and independent original-AEB expected fields, with no saved car values.
The Go test drives the actual protocol client with request echoes/checksums and
rejects any query absent from the fixture. Malformed successful payload lengths
fail instead of producing a partly populated document.

The earlier trace had matrix-helper arguments reversed: native550980's first
stack argument is the column and the second is the row. At541872 it pushes the
varying row then zero; captured frames query rows0..17,column0 of record203.
Correcting that eliminates the17 previously "missing" negative replies.

Native notes are now read too. At510b18..510d7d, record27's48 element bytes become
64 printable characters: each three-byte group supplies the high two bits for
one character and low six bits for the following three, then adds0x20. Record53
contains an official flag in bit7 of byte0 and a NUL-terminated28-byte description
at byte2;505134/51cc8f copy these into the file metadata.

The generated `native_model2568d.json` separates factory initialization values
from fresh read sources. Generate it with `build_native_config_schema.py` using
an isolated `--defaults-only` trace, its `--values-output`, and the separate wire
binding trace. Factory traces execute modes1/4 only, ignore saved field values
except shape, and bind their output values by SHA-256. The generator rejects
substituted saved-file/replay values. Supported profile guards currently require
ID0038340b, protocol0, timebase2560 and the captured capability words (allowing
the transient fuel-control bits), plus the default temperature selector0.

ReadNativeFields remains an intermediate API. ReadDocument now combines it with
ReadComponentFields and producer metadata; only that complete document is offered
by the acquisition owner and Save UI.

## Recovery checklist (completed; historical plan)

1. Validate component defaults, serialization order, dimensions and shared masks,
   including the runtime AutoCal variant. DFM matching alone is insufficient.
2. Resolve metadata query124/index1 at `52dc44` and its dependent optional branch.
3. Validate read-to-field transformations, temporary-buffer copies and aliases;
   offset joins are candidates. Preserve native unsupported-record defaults.
4. Build a Go serializer with a complete fresh read plan, then compare its output
   against native AEB using controlled offline fixtures. Do not copy an old car
   configuration as a substitute for fresh reads.
5. Add a minimal Save ECU configuration action through the acquisition owner.
   It must finish or report failure without producing a partial "complete" file.

## Component factory conversion milestone

`autocal_defaults.py` executes original413f9c with a DFM-backed form object,
including the real feature16 predicate and module selectors0/4. It recovers35
published fields and both sets of runtime engineering defaults/limits. Published
field names are checked against the DFM. The final reset loop is skipped here;
`component_defaults.py` separately executes original8c8650 (engineering→raw) and
8c8ddc (raw→file value), with original callbacks and the verified default reducer
ADC curve. All external calls are whitelisted; no saved configuration is read.

The crucial storage property is **StoreUserValue**, at object121, constructor
true. RTTI encodes its getter/setter as `210100ff210100ff`; its property name is
`StoreUserValue`. `OldReadFileMode` is a different property at135 and must not be
used to select output representation. The corrected catalog retains both.

The compressed native fixture `internal/config/testdata/component_defaults.json.gz`
contains553 default fields for module0 and577 for module4, plus exhaustive raw-word
conversion transitions for the three custom PreInj callbacks. Go verifies all1124
standard formatting cases (the six custom default cases are retained separately).
It now includes precision quantization at8c9050 before final `%g` formatting.
Native custom-call shims explicitly invalidate Unicorn's translated-code cache
when regenerated; clearing only the disassembler cache is insufficient.

571 of577 native factory values agree with the saved module4 file. The other six
are MODULE_VERSION and five freeze-frame flags whose saved state differs from
factory initialization. Do not import those saved values as factory defaults.
A fresh unsupported module read must use the native default instead of inferring
an ECU module version from a previous host configuration.

Reproduce the factory evidence with the research Python environment:

```sh
python autocal_defaults.py researched.exe --output /tmp/autocal-defaults.json
python component_defaults.py researched.exe /tmp/autocal-defaults.json \
  --custom-tables --output /tmp/component-defaults.json
```

Both tools are in `go/research`. The conversion report contains only native factory
values and synthetic exhaustive inputs. `%g` string spelling is inferred from the
native format literal; the conversion arithmetic executes original code. Remaining
product work is component read/schema assembly, final metadata and the Save action.

## Complete export implementation

`config.ReadDocument` combines all 1787 native fields with 553 (module0) or
577 (module4) component fields. Factory defaults and exhaustive custom conversions
come from isolated original native execution, independently of saved car values.
Fresh legacy protocol0 cannot read extended module371, so it selects native
module0: 2340 settings rather than a host-cached module4 file's 2364. It does not
reuse the earlier configuration's optional module version or freeze-frame flags.

`EncodeDocument` embeds the compatible file obfuscation key; no AEB install is
needed. The read-only verifier decodes using Resources.dll independently and
re-encodes through this production API: the original file matches all 47797 bytes.
Public synthetic original-code fixtures verify native fields, both component
variants, custom callbacks and a complete encrypted configuration. Byte identity
is a format/codec check; fresh metadata and live values naturally change files.

Save queues reads on the acquisition owner, uses a fresh per-export cache, and
pauses polling until complete. Only validated CA/10 unsupported replies fall back
to verified native defaults; transport failures stop polling without retry. Stop
and window closure cancel between bounded transactions. Active owned overrides
prevent export. Partial or cancelled exports create no configuration file.
Files are created exclusively with mode0600 in the existing export directory.
This full export has not yet been exercised on the car; new ECU writes and file
restore remain separate manual validation tasks. Import/restore is not implemented.
