# Bank 2 correction

Vehicle setup includes Bank 2 correction and one Edit bank correction action on
supported ordinary MODELLO_2568D configurations. The editor accepts whole native
levels from−20 to20. No percentage unit is inferred from the integer scale.

A uniform bank shows its signed value. A nonuniform bank shows Varies and opens
with an empty input, so opening the editor never selects a replacement value.
The editor explains that the chosen value replaces all twelve correction points.
Review presents one Bank 2 correction row, for example Varies (−6 to+5) →−3,
with the individual changed points available underneath in numeric order.
These points are not cylinder numbers. Engine and injector settings remain
independent of this editor.

The [AEB-authored manual, p.11](https://lpgautosupplies.co.uk/wp-content/uploads/2021/03/AEB-SOFTWARE-MANUAL.pdf)
describes this control as altering the second bank's gas fuelling when banks are
out of balance. Its harness description differs between four-cylinder and
six/eight-cylinder installations. Prado View does not infer physical cylinder
numbers or change chart channel assignments from that description.

## Native evidence

Constructor4344ad binds EditCorrBancata2 to engineering enum158. Both normal and
MP32 numeric widgets bind the same Enter handler470a90 and declare−20..20 with
whole-number steps. That handler passes the requested value to native indexed
setter50a990 for indices0..11 and reads index0 through50905c for display.

`research/bank_correction_evidence.py` executes this complete handler with all
transport intercepted. It checks492 cases: every editor input on six ordinary
MAP/diagnosis profiles, from uniform and nonuniform baselines. Every case writes
twelve signed bytes to record158 and replaces the cache at2684 with the requested
level. It additionally verifies3,072 signed getter cases: all256 raw-byte values
at all twelve indices. No UI, OS, serial device or firmware behaviour executes.
The report retains the EXE hash and handler/constructor fingerprints.

The retained November8 physical read includes request289ec6 and an acknowledged
twelve-byte reply. The separately captured native bulk restore also establishes
record158 serialization. The legacy unsigned nine-point sensor-axis routine is
still a different path and is never called by this editor.

## Draft, availability and restore

`ReadBankCorrection` checks the established ordinary Flag1/Flag2 and module
profile. Those Flag1 encodings have the two-bank bit state. The live four-byte
profile reply and complete twelve-byte158 vector must match the assembled file;
missing, malformed or stale evidence withholds this editor. No file default is
presented as a measured bank value. Other configuration editors remain usable.

`EditBankCorrection` is a pure complete-file transformation. It changes all twelve
signed correction keys, clears the manufacturer flag on a mutation using the
shared editor policy, and preserves every unrelated setting. Uniform custom
signed values outside the native widget bounds remain exact on a no-op request;
new replacements follow the widget bounds. Nonuniform values are never silently
flattened by reading, opening or saving the original file.

The existing complete-load owner preserves the original backup, repeats its
baseline/access/override checks, writes the canonical twelve-byte vector,
finalizes/reconnects and verifies the complete configuration and raw payloads.
No engine-stop software gate is added. Restoring the original backup restores a
nonuniform bank rather than applying its first value to all points.

Go tests compare the complete native cases, signed-byte domain, no-ops,
unrelated-field preservation, profile/availability checks, complete plans and
readback. HTTP/demo tests exercise review without writes, signed loading,
original backup, restoration of the nonuniform bank and invalid requests. Owner
tests verify158 before the programming date, no write after a backup-time bank
change, and fatal rejection of corrupted final readback. The visual pass checks
the empty nonuniform input, bounds, summarized review, individual ordered values
and simulated loading. Physical fuelling behaviour remains unvalidated; successful
readback does not establish an appropriate correction for a vehicle.
