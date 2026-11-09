# Configuration comparison and guarded loading

Open a complete `.ml8` file, then choose **Compare with ECU** to review changes
against a fresh owner-side read. **Compare file** compares two backups offline.
Only changed settings are shown. Application/OS producer strings, the saved file
name and vector3's momentary fuel-request bits are excluded; notes, vehicle
identity/settings, unknown fields and module differences are retained.

**Load into ECU** is enabled only when every difference can be represented by
verified scalar15/16/17 operations (reducer threshold, mode/speed and delay).
If any other setting differs, the entire load is refused. It never writes a
supported subset of an otherwise different file. This is deliberately not yet
an implementation of AEB's full bulk-load procedure.

The review contains the complete baseline and target documents. The serial owner
rereads the ECU before any write, checks the whole baseline again, saves an
exclusive complete backup and prepared audit record, and uses the established
write/readback path. A complete final read must match the target comparison.
Changes after review invalidate it. Demo files cannot be loaded into real ECUs.
Action evidence uses `configuration_action` / `restore_configuration` and retains
the pre-load backup path; verified loads appear on the chart timeline.

Unknown fields and unsupported profiles block loading. No-op file loads are
not offered. Celsius aliases preserve exact saved bytes and explain a raw-byte
difference where the displayed degree value is identical. Existing overrides,
transport failure, lost acknowledgements and readback mismatches retain the
existing configuration-action behaviour.

## Full AEB bulk-load work still outstanding

The known EXE's FormFile first loads the file using serializer mode1 at
`0x4ae1f3`, then calls mode0x18 at `0x4ae46b`. The serializer is `0x50c138`.
An isolated synthetic core trace (mode1 then8, boundary50c369..54c1cc) observed
774 calls to scalar, vector, indexed, matrix-element and matrix-row helpers.
See `research/restore_sequence_evidence.json` and `trace_native_restore.py`.
The trace does not execute serial I/O or original OS calls; its clock is synthetic.

The bulk path also writes state without file bindings, including fault vector29,
override172 and operating counters59/60. These values originate in the live
native object, not the saved file. The trace's zero/default runtime values must
never be used as a production restore plan. Dynamic component callbacks, native
map padding, mode0x10 prefix and finalisation/reconnection remain outside that
trace's coverage.

Reproduce the core trace from the repository root with the existing isolated
Unicorn/Capstone research environment:

```sh
python3 go/research/make_restore_fixture.py --output /tmp/restore-synthetic.ini
/tmp/aeb-schema-venv/bin/python go/research/trace_native_restore.py \
  /path/to/__out_release_S.exe /tmp/restore-synthetic.ini \
  --output /tmp/restore-core-trace.json
```

Output paths must not exist. The trace file is private (0600) because using an
actual decoded file instead of the synthetic input would retain its values.

After the core writes, the native routine calls DLL interface slot90 (handler
`0x418368`) with selector0x12, a five-byte buffer and a count pointer, then
performs disconnect/reconnect behaviour. The DLL builds a generic command and
exchanges the same buffer. Its vehicle-level purpose and complete load lifecycle
have not been validated. A short capture of AEB loading a freshly saved,
unchanged current configuration is the next independent evidence needed before
exposing arbitrary full-file bulk restore. The guarded scalar loader does not
send this generic command or reset/reconnect the ECU.

## Offline validation

Tests cover file/file and file/ECU comparisons, host metadata and fuel-request
bit exclusions, raw threshold aliases, unknown/unsupported fields, demo-file
refusal on real sessions, complete baseline staleness, backup failure, lost ACK,
and full exported-document comparison after supported writes. Controller tests
exercise the compare/restore endpoints and verify the pre-load backup. Go tests,
relevant race checks and frontend checks/tests pass. The demo visual pass checked
offline comparison, reviewed loading, and a cylinder change blocking the entire
load. No vehicle restore was performed. Full native bulk restore awaits the
later AEB capture requested during this work.
