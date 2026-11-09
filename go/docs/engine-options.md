# Engine options

Vehicle setup now includes independent Valvetronik and MultiAir settings. These
are ECU adaptations, not automatic detection of engine hardware. The ordinary
MODELLO_2568D profile uses staged file edits, named comparison, an original full
backup and verified complete configuration load. Physical validation is pending.
Changing an adaptation neither changes cylinder/RPM setup nor resets injectors.

## Verified native paths

`research/engine_options_evidence.py` executes the complete primary checkbox
handlers479a24 and479bac against synthetic objects and intercepted transport.
The native500f08 flag setter executes; resource lookup, dialog and UI operations
are modelled. MultiAir's4fd5ac finalisation is a recorded boundary, not executed
inside the probe. No native application, initializer, OS or serial entrypoint
runs. The EXE hash and handler/gate/finalisation fingerprints are retained.

Valvetronik uses enum2, Flag3 bit4. MultiAir uses enum3, Flag3 bit8. Both flags are
in the four-byte192 vector with Flag4. The84 handler cases cover sibling flags,
Flag4, enabling/disabling, accepted/rejected MultiAir confirmation and init guards.
A rejected MultiAir dialog returns the checkbox to its previous state and issues
no write or finalisation. Accepted MultiAir writes the flag then calls4fd5ac;
Valvetronik shows an informational message when enabled, without another reset.

4fd5ac checks the transport, submits command18 with the native payload and waits
for completion. GasScope uses the already established complete-load finalisation,
reconnect and verification sequence, rather than introducing a second immediate
writer. Opening/cancelling/reviewing an edit never sends an ECU command.

Native UI44f3a2/44f3ec enables both controls through50790c (or a global override
whose meaning is not assumed here).50790c requires available194 and byte6 bit128.
GasScope uses that measured capability, fresh192/Flag4, and the established
ordinary flag/sensor profile. Missing/malformed capability or stale flags blocks
a changed adaptation. A file-only draft can be prepared offline; its connected
load must independently pass these checks. Existing saved values remain visible
when editing is unavailable. The retained fitted capture advertises the bit;
this is not evidence that the vehicle physically has either system.

The complete native core audit in `engine_options_profile_evidence.json` checks
all four0/4/8/12 option states using synthetic file load/read/write traces. All395
read descriptors,1784 file bindings and774 writes retain their layouts; only the192
flag values differ. `audit_engine_options_profiles.py` reproduces this comparison.
This is a core schema check; component metadata and arbitrary firmware remain
outside it. Existing ordinary-profile component support is unchanged.

## Other engine controls remain research work

Camshaft binding is now established by `research/camshaft_evidence.py/.json`:
object234 is the byte249 `Accensione-Cambio.CamshaftTeeth` component. Checkbox489f94
sets4/0. Enabling calls504d28(true), clearing scalar20 bit128 on model38 while
preserving its other bits. Disabling conditionally delegates to signal-type
handler479ec4, including finalisation; other-model reset branches remain separate.
Capability507c6c requires194 byte11 bit8. The retained fitted capture does **not**
advertise it and returns canonical CA10/unavailable for249. This is hash-checked
static-route plus captured-availability evidence, not execution proof of the
complete coupled workflow. No camshaft editor is claimed, and default file zero
must not become a fabricated ECU value. Complete workflow/component mutation and
other supported hardware contexts remain in scope.

[Injection-strategy/turbo evidence](injection-strategy.md) now establishes the
three separate strategy flag words, native readback indices, complete accepted/
rejected outer handlers and fourteen factory-mask traces. Current measured
strategy/turbo readouts are implemented. Coupled preset editing, profile readback
validation and runtime-only turbo effects remain unfinished; ordinary profile
restrictions are unchanged.

## Checks and vehicle follow-up

Tests compare accepted native handler results, exact sibling/no-op preservation,
fresh capability/read data, individual/combined review and192/53 restore planning.
Owner tests verify backup-before-write, reject a Flag4 race after backup and catch
untouched pulse data corrupted after finalisation. HTTP/demo tests exercise drafts,
review, backup, load and restoration. Frontend and visual checks use demonstration
hardware only. Follow the consolidated vehicle checklist for physical validation;
restore the original adaptations before running the engine.
