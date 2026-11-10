# Factory calibration-map reset

Calibration map → Reset map stages the factory calibration for the current
injector type. It opens and focuses the normal comparison, with an explanation
that axes and related calibration settings are included. No ECU write happens
until Load. The existing original backup, fresh baseline/capability checks,
acknowledgements, finalisation/reconnect and complete readback apply. Restore the
actual saved backup to undo a reset. Recordings mark the verified operation as
“Calibration map reset”. Vehicle validation remains pending.

The default-temperature/module0 profile and the existing30 audited injector
presets are supported, with Sequential, Sequential MJ or Full group. The engine
strategy, injector identity and turbo setting stay as read. Unsupported or
unavailable live reset sources do not expose the button. Reset is an explicit
operation even when the strategy selection has not changed; selecting the same
strategy in Vehicle setup remains a no-op. A reset cannot be combined with a
strategy/turbo edit in one request.

## Native routing

Primary ButtonAzzeraMappaClick476058 confirms first. Reply7 returns without a
reset. The accepted data branch asks the installed DLL selector for the current
ECU/fuel/strategy/software-injector resource, then calls50c138 with mode9, mask2,
progress enabled1 and custom arguments `[1, injector, fuel]`. This is the same
factory-data mask used by strategy changes, with a different progress argument.
Full group additionally sets all twelve55 time words from the native b5f618
constants through501cdc, then finalises through4fd5ac. No flag change is requested.

`research/map_reset_evidence.py/.json` executes180 confirmation/data routes:
30 exposed injector types ×3 established strategies ×accept/reject. Progress-window
construction and final redraw are explicitly skipped UI slices. Factory loading
is recorded, not executed in this outer proof; resource selection is modelled from
the existing hash-bound DLL evidence. Original selectors and the full-group axis
setter execute. This is not a claim that the entire UI/OS event executed.

The separate `audit_map_reset_core.py` runs the isolated core with the reset's
progress argument enabled. `map_reset_core_trace.py` changes only the recorded
progress flag and intercepts progress-window child enumeration in the shared
trace harness. All60 prior synthetic inputs/resources are hash-checked: factory
and independently perturbed baselines for all30 injector types. The337
parameter-backed results match the established reset model exactly; unrelated
parameter-backed values remain unchanged. Native transport/progress drawing is
intercepted, so these are data effects rather than observed hardware transactions.
The common model's manufacturer0 metadata follows the existing loader policy.

The337 data fields comprise156 stored K cells,12 RPM words,12 petrol-time words,
12 open-loop time words,144 advanced-calibration difference cells and factory
state188. The manufacturer marker makes338 model entries. The additional stored
K row participates even though the direct editor displays twelve rows. The149
manual load levels are preserved by this native reset; they are not inferred to
be zero. Unavailable ECU records are not promoted from file defaults into writes.

A separate product-dependent software-code32 branch substitutes resource9 and
null custom arguments. That type is not one of the installed30 audited choices;
its factory-data model is not inferred or exposed. Other product/module/sensor
profiles remain part of the broader applicability investigation.

## Implementation and validation

The existing typed StrategyEdit gains explicit `reset_map`, reusing its native
preset model and exact-target validation. This preserves the durable transaction
owner and its fresh reset-source checks after backup. The metadata flag travels
through staging, offline/live comparison and load; it cannot authorise unrelated
changes. Original custom backups use the independent complete-file restore path.
The reset has a separate `reset_map` audit/recording operation and verified marker.

Go tests check all30 preset outputs, native routing/core evidence and unchanged
settings, original backup/load/return, reset events, mixed-target rejection,
changed map/injector/flags, failed acknowledgement, readback corruption and
cancellation after the last write. HTTP/demo tests exercise inert drafts,
file/live review, strict requests, loaded state and original return. The visual
pass verifies direct focus on review, readable grouped differences and a successful
demo load with backup. Full hardware validation remains on the consolidated list.
