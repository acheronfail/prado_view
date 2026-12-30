package autocalibration

import "fmt"

// RuntimeMode retains the native ten-byte record217 reply. Bit0 of byte0
// selects active legacy advanced calibration; other bits/bytes remain opaque.
// It is runtime state, not proof of capability or an instruction to start it.
type RuntimeMode struct {
	Raw            [10]byte
	AdvancedActive bool
}

func DecodeRuntimeMode(payload []byte) (RuntimeMode, error) {
	var mode RuntimeMode
	if len(payload) != len(mode.Raw) {
		return mode, fmt.Errorf("calibration mode requires the researched ten-byte vector; received %d", len(payload))
	}
	copy(mode.Raw[:], payload)
	mode.AdvancedActive = mode.Raw[0]&1 != 0
	return mode, nil
}
