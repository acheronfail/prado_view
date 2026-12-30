# Used emergency-start counter

Prado View implements AEB's independent **Azzera partenze** action under Live →
Diagnostics → Emergency starts. A measured count and one Reset count button are
shown; zero is displayed as zero, missing data is omitted, and the reset button
is absent for zero or a replay. This changes the used count, not allowance213.
It is not an engine-start command. Physical validation remains pending.

## Native evidence

`emergency_starts_evidence.py` executes the complete primary form event
47bef0..47bfd0, its real enum78 setter509760, getter507eac and integer conversion.
Getter case50883a obtains byte78 through55086c; the value is an unscaled count.
The event writes zero via550a1c and rereads78 before caption formatting.

The 2,048 cases cover all256 initial counts, modelled transport acceptance/refusal,
and four original metadata bytes. String/resource/exception/caption scaffolding
is explicitly modelled; the value supplied to the formatter is checked, not
fabricated rendered text. Neither the application entrypoint, OS, serial device
nor actual ECU executes. The EXE and routine hashes are retained.

A changed nonzero count also invokes native5052f0/5052a4: if metadata53[0] bit7
is set, a byte-index0 write clears that bit. Other bits survive. Native4fbfe4
marks local state dirty; it is not a protocol finalization command. The earlier
bounded write proof used a zero cached count and therefore missed this dependency.
The independent reset uses neither a bulk configuration preamble nor reconnect.

The original fault-clear event4a9248..4a925c calls the same enum78 setter after
its five fault-byte clears, so it has this dependency too. Prado View now verifies
the marker update in both paths. Its fault-clear button names both effects when
the measured count is nonzero. The independent reset never writes fault29,
allowance213, override172, operating-hour59/60/86 or any calibration data.

## Owner and persistence

The independent action uses the existing exclusive serial owner on supported
identification0038340b/legacy protocol. It requires an exact positive byte78
read matching the displayed nonzero count, no injector overrides/check, a fresh
30-byte vector53 and durable prepared audit before writing. Count, override and
metadata are rechecked after storage. There is no blanket engine-stop condition.

It sends one zero write78 and, only if required, byte53[0] with bit7 cleared.
Every ACK must be empty and validated. After sending, cancellation does not skip
readback: a fresh diagnosis must report zero, and all30 metadata bytes must match
the original with only the native bit change. Uncertain ACK/readback terminates
the stream without retry. Before/after evidence, each write/ACK, metadata reads
and completion time are saved even when chart recording is off. The final result
is synced before the owner reports success.

The action is `diagnosis_action/reset_emergency_starts`; replay reconstructs the
counter from raw parameters rather than trusting stored derived JSON. A real
verified action requires zero readback, exact metadata preservation, and all
expected acknowledgements. The fault-clear history filters its own operation so
an independent reset cannot be displayed as a fault clear. Verified resets have
their own chart event. No `.ml8` field or configuration restore write is added.

Normal diagnosis polling now reads optional78 at its existing three-second
cadence. Only the aligned checksum-valid unsupported replyCA/10 is omitted;
malformed or transport failures are not replaced with zero. Legacy recordings
without this optional parameter continue to load.

## Validation

Native-case cross-checks, strict decoder/replay tests, byte-frame checks,
simulated owner transactions and demo HTTP/audit/replay checks cover the workflow.
Refusals include unknown profile, stale/zero/unavailable/malformed count, active
overrides/check, cancelled work, storage failure and post-storage count/override/
metadata races. Lost counter/metadata ACKs, nonzero readback and unrelated metadata
changes are rejected without retries. UI/demo inspection confirmed3 →0 while
faults and live charts remain available without recording. Use the consolidated
vehicle checklist to validate actual firmware acceptance and operation later.

```sh
python research/emergency_starts_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/emergency-start-counter.json
go test ./internal/acquisition ./internal/gui ./internal/telemetry ./internal/protocol \
  -run 'TestEmergencyStarts|TestFaultClear'
```
