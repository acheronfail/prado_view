# Calibration-map axes

Calibration map → Map axes exposes the twelve RPM columns and twelve petrol-time
rows for the established ordinary12×12 profile. Edit axes stages explicit points,
previews changed stored times and opens the existing comparison. Review and Cancel
remain visible while scrolling. Loading uses the original backup, fresh complete
baseline/capability checks, programming acknowledgements and full readback.

RPM entries are whole200..8000. Time entries use0..30ms in0.01ms steps. An unchanged
rounded time preserves its exact original raw word, including custom values.
Changed time words use the measured native conversion `floor(ms/0.00256+0.5)` at
clock2560. Zero is a valid first time point. Both complete axes must increase
after storage. No K values, extra stored row,149 levels or unrelated settings
are recomputed. RPM61 is shared with the petrol injection filter: changing these
headings also changes its RPM headings without modifying113 values.

## Native source and effects

The primary ButtonModificaRifTarClick4559d0 opens constructor4ea4ac through class
pointerb8acf8. The VMTb8ad50 names **TFormCentriCelleK**, not the separate forms
TFormRiferimenti or TFormRifAutocal. Its published fields bind EditRifGiri0 at450
and NumEditRifMap0 at408. Subsequent controls are followed through their314 links.
The DFM declares twelve points per axis and the bounds/steps above; the native
constructor reveals RPM points7..12 when the runtime column count exceeds6.
The ordinary software map has12 columns and12 displayed time rows.

Complete OK4eb498 first validates RPM ordering, then writes all twelve61 slots
through501c00. It then validates the requested floating time ordering and writes
all twelve55 slots through501cdc. The native setter adds0.5 and truncates using
clock2560; getter501c64 returns the resulting time. No interpolation/regridding of
K values occurs. Metadata follows the existing native update.

An invalid time axis can therefore leave AEB's RPM changes already applied.
Prado View validates the whole staged candidate before offering a load. It writes
only actual changes through the existing complete-file transaction. Its stored
ordering guard also prevents raw collisions; the native floating comparison alone
can admit distinct arbitrary fractions that round to the same word. Those extra
fraction cases are retained as research, not offered by the0.01ms UI.

`research/map_axes_evidence.py/.json` executes all3001 time setters/getters from
0..30ms in hundredths and21 complete OK events: valid edits, zero first point,
RPM/time collisions and reversal, plus the raw-rounding collision. It asserts
class routing, published fields, DFM bounds, complete axes, exact61/55 writes,
unchanged156 K cells and16 correction slots, focus/error and completion state.
UI, message, focus/close and transport boundaries are intercepted. No entrypoint,
OS, Wine, real serial or app window executes. Original setters/getters, ordering
checks and metadata helpers execute.

## Admission and verification

The editor requires ordinary flags, MODELLO_2568D and12×12 software dimensions.
Live axis changes require positive complete matching55/61 reads, matching flags
and clock121=2560. Missing, short or stale axis data blocks the complete load.
Raw evidence is validated independently of editor bounds/order so original custom
backups remain restorable. Existing independently audited strategy restores retain
their own profile/dependency admission.

Go and frontend tests compare every retained time codec, staged data effects,
zero, custom rounded no-ops, invalid values and complete-axis ordering. Simulated
owner tests cover original backup/load/return, clock/extra-row/opaque-sibling races,
failed acknowledgement and unrelated readback corruption. HTTP/demo tests verify
strict requests, inert staging, comparison, load and original return. Physical
validation remains pending on the consolidated checklist.

## Even spacing

During Edit axes, Space evenly fills either axis up to a chosen maximum. RPM
maxima are whole200..8000; time maxima are whole5..30ms. The eleven initial RPM
points use successive multiples of integer `maximum/12`; the final point is the
exact maximum. Time uses successive floating additions of `maximum/12`, rounded
to0.01ms by the native numeric widget, then the existing55 wire conversion.
This is spacing of axis points, not interpolation or regridding of K values.

Native4eb7e0 and4eb868 update only the dialog widgets. Their complete events plus
original integer assignment and floating rounding/cache assignment are executed
in `map_axis_interpolation_evidence.py/.json`. Formatting/parser boundaries are
explicit models. All7801 RPM maxima and26 time maxima match. Seventy-two complete
combined generation/OK events assert exact axes, writes, unchanged K/149 data and
completion. The widget's integer setter preserves generated values below its
manual input minimum: maximum200 produces16,32,...176,200. Prado View retains this
native generator behaviour while continuing to validate direct entries separately.

Generation is performed before explicit point overrides, independent of request
map order. The reserved typed `rpm_max`/`time_max` inputs let the backend reproduce
the generated baseline rather than trusting arbitrary out-of-range point data.
Refilling one axis replaces its draft points and retains the other axis. Exact
no-op generation preserves the original file. Every generated result remains a
draft; Review lists grouped RPM/time points in numeric order before loading.

Go/frontend tests match every retained case, boundaries, original no-ops and
post-generation refinements. Simulated owner tests now load generated low RPM
points, verify readback/backup return and exercise the existing failures/races.
HTTP tests cover strict generated inputs and inert staging. The demo visually
verifies generation, refinement, grouped comparison and load with a backup.
Physical validation remains pending. The reference-editor declaration is now
implemented for this ordinary12×12 workflow; map variants, adaptation and
contributions remain independent investigations.
