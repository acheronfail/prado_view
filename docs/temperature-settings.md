# Gas temperature limits

The supported ordinary legacy MODELLO_2568D profile has normalized Flag1
0x2480 and Flag2 0x89. Low/high controls now support all21 established reducer/gas
sensor combinations from selector134. Unknown/custom selectors remain excluded.
The separate reducer changeover control retains its existing profile/bounds.

Native setter50594c stages the input through float32, converts it to an ADC byte,
and writes indexed record81. Getter5058c8 converts that byte back to the displayed
integer temperature. In the ordinary legacy branch, index1 uses the gas inverse
4f65c0/forward4f6454; index2 uses reducer inverse4f6364/forward4f61f8. These follow the actual configured curves; the English field label does not
determine which conversion helper the native code uses. TemperatureOptions expose requested,
raw and actual values; the frontend shows quantisation before review.

| Control | AEB handler | Record81 element | Input bounds |
| --- | --- | --- | --- |
| Low gas temperature | 479d60 | 2 | -20..15°C, step1 |
| High gas temperature diagnosis | 47be94 | 1 | 110..140°C, step1 |

Checkbox handler479e34 sets index2 to -40°C when unchecked and 0°C when checked.
Refresh44f4b5 checks converted threshold > -40°C. The off sentinel is ADC247 for
the default curve and is re-encoded for the selected reducer curve. It is not a
separate feature-enable bit. For reducer1 (1k Landi), native -40°C encodesADC255
but displays-38°C, so the refresh remains checked. Prado View exposes
`can_disable=false`, disables that Off action with an accessible explanation and
rejects a programmatic Off request rather than claiming it was disabled. Low
threshold and high diagnosis edits remain available. This describes native host
representability; firmware off-sentinel behaviour still needs vehicle evidence. Editing one control
retains all other record81 bytes, including indices0/3. Selecting the current
value does not re-encode a custom raw value. Actual mutation clears the official
flag, as in AEB. Drafts reuse complete-file comparison, backup and verified restore.

AEB reads the 30-byte capability vector194 at550eec/5108c5. Predicate507834 requires
capability byte6 bit0x02 for low fallback; 507a2c requires byte8 bit0x20 for high
diagnosis. These bytes occupy expanded object23c8 onward, but the saved AEB file
does not serialize them. Fresh configuration reads retain availability separately.
A missing/unsupported capability read does not expose live temperature controls.
High-limit visibility also requires record28 group2 bit0, matching4536f4..45372a.
This editor does not enable diagnosis or clear faults. Offline files can be
edited without pretending that file defaults are measured ECU capabilities.

Reproduce native evidence with Unicorn2.1.4 and Capstone5.0.9:

```sh
python research/temperature_settings_evidence.py /path/to/__out_release_S.exe \
  --output research/temperature_settings_evidence.json
```

The script hash-checks the EXE, checks DFM control bounds and toggle constants,
and executes only the native temperature setters/getters and whitelisted pure
helpers. Serial calls are intercepted. Entry points, GUI, imports and OS code
never execute. The original fixture covers all31 high inputs,36 low inputs and the off
sentinel on default curves. With `--all-sensors`,
`temperature_sensor_settings_evidence.json` covers all1,428 setter/getter cases
on the21 known combinations, retaining raw ADC and actual integer Celsius. x87 control0x1272 is an
explicit 53-bit emulation setting. This is offline evidence, not vehicle testing.
See [vehicle-test-checklist.md](vehicle-test-checklist.md) for pending car cases.


## Selected-curve validation

The same hash-checked harness seeds the known ECU identity, ordinary selector,
flags, timebase and independently recovered reducer/gas curves. All writes remain
intercepted. Hook removal after each isolated run prevents retained emulator
callback cycles during the full matrix.

```sh
python research/temperature_settings_evidence.py /path/to/__out_release_S.exe \
  --all-sensors --output research/temperature_sensor_settings_evidence.json
```

Go tests compare every requested/raw/actual option against the1,428 native cases.
They verify sentinel representability, all21 staged vector plans, unchanged sibling
thresholds, complete simulated readback, already-off no-op preservation and
rejection of stale live vector evidence. Capability194 and diagnosis28 gates remain
in force. Known sensors are checked against actual selector/flag replies, not
inferred from the saved configuration alone.

Demo tests change sensors, edit available thresholds, load them with backup and
return to the original complete configuration. A visual pass checked Bosch/2k2
controls and the Landi disabled-Off explanation. The editor still previews actual
stored values (for example129°C→130°C). No independent diagnosis enable bits or
fault memory are changed by these temperature edits.
