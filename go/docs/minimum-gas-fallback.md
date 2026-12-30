# Temporary petrol at minimum gas injection time

Configuration → Petrol operation now includes **Minimum gas injection time →
Temporary petrol**. It is one staged checkbox, sharing named review, original
backup, native complete restore and verified readback with other petrol settings.
No injection-time threshold or hysteresis is invented. The two additional160
inputs still have no established task names and remain outside the editor.

## Native behaviour and eligibility

The complete checkbox47b4f4..47b524 and real500f08 setter establish Flag3 mask
0x8000 in vector192, preserving Flag4 and unrelated bits. Temporary read-only1190
suppresses writes. The existing `petrol_extensions_evidence.json` retains192
handler cases and40 capability/enable contexts.

The native5079c0 predicate requires positive194 availability and byte8 mask2.
Refresh45c83c..45c89f also requires advance injection sequence to be unchecked.
That refresh explicitly hides the checkbox even when enabled; visibility is
independent of the firmware predicate. Prado View intentionally provides its own
small configuration control after these measured eligibility checks. It does
not claim to reproduce AEB login/product visibility or prove physical behaviour.

`minimum_gas_sequence_evidence.py/.json` executes the enum27 getter and native
45c63f..45c678 refresh binding across16 inputs: advance sequence is Flag1 mask
0x20. Eight bounded45d464..45d4d8 setter prefixes confirm that mask and sibling
preservation. These prefixes are not the complete advance-sequence workflow:
its later checks, fuel-radio callbacks and other writes remain separate work.
Prado View's ordinary profile already excludes0x20; this increment does not add
an advance-sequence switch or widen that profile.

`minimum_gas_capture_evidence.py/.json` verifies positive3/192/194 read shapes,
checksums and framing from the retained official vehicle capture. The fitted
ECU advertises minimum-gas fallback, with advance sequence off. Only relevant
Boolean state, transaction metadata and payload hashes are published. No private
configuration payload or new vehicle operation is included.

## Complete-file compatibility

`audit_minimum_gas_profiles.py` runs complete native core file load/read/write
under768 ordinary MAP/sensitivity/diagnosis/idle/contribution/valve/Monofuel/
partial-petrol/fallback contexts. Flag4 is fixed0 in this layout audit. There are
395 identical read descriptors,1784 identical file bindings and774 write calls;
only expected3/192 flag values differ. Fingerprints match the prior partial-
petrol audit. Synthetic traces stay in a private temporary directory; the compact
summary is `minimum_gas_profile_evidence.json`.

The component audit uses `component_defaults.py --map-profile-audit
--minimum-gas-profile-audit`, checking all four flag-word read addresses. All553
encode/decode entries are identical across768 contexts with no flag-word reads.
The retained artifact is `minimum_gas_component_evidence.json`. These audits
establish native layout/conversion compatibility, not firmware write acceptance.

## Staging and verification

`ReadMinimumGasFallback` requires the supported ordinary model/profile and fresh
matching3/192 flags. Live editing also requires a complete positive194 reply and
its advertised bit. Saved files allow staging; comparison with the actual ECU
rechecks eligibility. Missing192 must block the compound restore rather than
silently omit this change. The complete192 vector and metadata siblings remain
preserved. Exact no-ops preserve the original bytes.

Tests cover native routing/captured eligibility, both complete-layout artifacts,
named review, no-op preservation, flag siblings, original backup/load/return,
missing/malformed/stale capability and flag evidence, preflight capability/sibling
races, rejected ACKs and corrupted readback. HTTP staging performs no ECU write.
The demo toggle/review/load flow has been visually checked. Physical operation
and restoration still need the consolidated vehicle test.

From the repository root, with the established isolated research environment:

```sh
python go/research/audit_minimum_gas_profiles.py /path/to/__out_release_S.exe \
  --baseline /path/to/synthetic-baseline.ini \
  --output-dir /tmp/minimum-gas-core --workers 4
python go/research/component_defaults.py /path/to/__out_release_S.exe \
  go/research/autocal_defaults_evidence.json --map-profile-audit \
  --minimum-gas-profile-audit --output /tmp/minimum-gas-components.json
python go/research/minimum_gas_sequence_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/minimum-gas-sequence.json
```

All native OS/UI/transport boundaries are intercepted or explicitly modelled;
no executable entrypoint, application startup, credential check or serial I/O
executes in the research harnesses. OBD remains excluded.
