# Petrol extensions: routing and dependent resets

The ordinary petrol editor and its [partial-petrol switch](partial-petrol.md) are
implemented offline. This report retains the native extension-routing evidence;
additional unnamed timing fields remain under investigation.
`petrol_extensions_evidence.py/.json` retains192 minimum-time flag branches,
80 partial-petrol branches,40 capability contexts,6 timing-access contexts and16
executions of the real VCL radio checked-property/Click dispatch. No application,
window, OS or serial device executes. The complete partial-petrol compatibility audit and compound editor now follow
this evidence; physical firmware operation remains unvalidated.

## Partial petrol is inverted and can reset the high-RPM mode

`CheckParzializzaClick`475430 uses bool enum23 in500058, corresponding to
**Flag2 mask0x2000**. Checked clears the bit; unchecked sets it. The write branch
preserves Flag1 and other Flag2 bits and uses the established official-state
update. Read-only1190 prevents the write. The branch through4754d0 also disables
CheckModificaSequenza (advance injection sequence) for identification model-byte35; subsequent control refresh already
has its separate investigation. This bounded proof does not claim the complete
475430 event, which continues into further UI refresh.

If the resulting bit is set and the high-RPM Gas radio is not checked, the
handler calls that radio's checked-property setter with True. Treating the
checkbox as a standalone bit edit would omit its dependent operation.

The real TRadioButton VMT is74f1d8, with SetChecked75d7c0 at slot144. Native
dynamic dispatch5858c0/585890 finds inherited Click733fec. With no HWND, parent,
action link or messages, SetChecked invokes the bound OnClick when its value
changes to True and clicks are not suppressed. Setting an already-checked radio,
setting False, suppressing clicks or leaving OnClick unbound does not invoke it.
Window-message notifications are explicitly intercepted. The callback boundary
records its actual form/sender arguments; a callback body is not invented.

The DFM binds this radio to RadioGasAltiGiriClick474d98. Its previously executed
Gas branch clears Flag2 mask0x80 and sets high RPM8500, upper RPM9000, time160/1
zero and160/3 to11719 ticks, preserving160/0 and160/2. Together, the real property
dispatch and established event binding explain why turning partial petrol off
can require those Gas defaults. A compound production editor must account for
the current checked state and avoid inventing a callback when it is unchanged.

The subsequent384-profile complete core/component audit now establishes file
compatibility with0x2000 set and clear. Dependent defaults, staging/review and
verified backup/load/return are implemented; see `partial-petrol.md`. Recovery
of the individual handler alone was not used to widen the file profile.

## Two additional timings use an access gate

EditTempoBenzina0/2 are160 indices0/2 with the already verified0..30ms codec.
The bounded high-RPM UI slice475023..4751f4 enables them only when the selected
mode is Petrol or Contribution and the access predicate succeeds. Gas disables
both. Access is an explicit synthetic Boolean in this proof; the complete
application credential/string predicate is not executed or reproduced here.
Neither input acquires a new physical meaning from its index. Their task names,
role/product context and complete supported profile remain required before UI.

## Minimum gas-time fallback is enabled separately from visibility

The complete CheckGoToPetrolWhenTGasMinClick47b4f4..47b524 sets Flag3 mask0x8000
through500f08 enum15. It preserves Flag4 and every unrelated Flag1/2/3 bit.
Read-only1190 prevents writes. The native caption says **Temporary petrol mode
when tgas min**; this is injection-time terminology, not a gas-temperature flag.

Native5079c0 requires available194 plus byte8 mask2. The bounded refresh
45c83c..45c89f first explicitly hides the checkbox, then sets Enabled according
to that capability and whether CheckModificaSequenza (advance injection
sequence) is unchecked. It still projects the saved flag into Checked. Thus Enabled does not prove Visible. The later [minimum-gas fallback editor](minimum-gas-fallback.md) uses fresh
capability/flag evidence and complete-file compatibility audits to provide its
own staged control. It does not reproduce AEB visibility. The primary form
field table independently identifies a40 as CheckModificaSequenza. The enum27 getter/refresh now establishes advance sequence as Flag1 mask0x20,
already excluded by the ordinary profile. Its full coupled workflow and other
product routing remain unresolved.

## Extended idle delay remains a separate runtime parameter

The earlier retained proof establishes component445, mask255, seconds/10 and
194 byte19 mask64. It has no `.ml8` binding; the captured ECU does not advertise
it. Protocol reads already support extended addressing for negotiated versions1/2,
but the fitted legacy0 session cannot address445. Its independent write/backup/
readback sequence requires a compatible protocol/profile; a file key or a live
default must not be fabricated. OBD remains excluded.

```sh
python research/petrol_extensions_evidence.py /path/to/__out_release_S.exe \
  --output /tmp/petrol-extensions.json
go test ./internal/config -run TestPetrolExtensionsNativeRoutingEvidence
```
