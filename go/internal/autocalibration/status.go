// Package autocalibration models the legacy AEB calibration workflow.
// This package performs no ECU I/O. The exclusive acquisition owner implements
// the guarded basic workflow; physical reply/mode validation remains pending.
package autocalibration

import "fmt"

type Phase string

const (
	Collecting      Phase = "collecting"
	NeedsFinalising Phase = "needs_finalising"
	Faulted         Phase = "faulted"
)

// Status retains the entire five-byte native poll buffer. Fault and detail
// meanings remain available raw; Problems provides the recovered generic messages.
// NeedsFinalising is an ECU stage, not proof of saved or verified calibration.
type Status struct {
	Raw      [5]byte `json:"raw"`
	Stage    int8    `json:"stage"`
	Faults   byte    `json:"faults"`
	Detail   byte    `json:"detail"`
	Phase    Phase   `json:"phase"`
	Progress int     `json:"progress"`
}

// DecodeStatus interprets a complete legacy poll buffer using the native
// FormVisualizza dispatch. Hardware reply lengths still require validation;
// missing bytes must never be supplied from AEB's ASCII buffer initialisers.
func DecodeStatus(payload []byte) (Status, error) {
	var out Status
	if len(payload) != len(out.Raw) {
		return out, fmt.Errorf("calibration status requires five bytes; received %d", len(payload))
	}
	copy(out.Raw[:], payload)
	out.Stage, out.Faults, out.Detail = int8(payload[0]), payload[1], payload[2]
	// Native errors are dispatched before the stage, including stage12. Never
	// let a stale terminal stage hide a fault or trigger finalisation.
	if out.Faults != 0 {
		out.Phase = Faulted
		return out, nil
	}
	if out.Stage < 0 || out.Stage > 12 {
		return out, fmt.Errorf("unrecognised calibration stage %d", out.Stage)
	}
	if out.Stage == 12 {
		out.Phase, out.Progress = NeedsFinalising, 95
		return out, nil
	}
	out.Phase, out.Progress = Collecting, int(out.Stage)*100/13
	return out, nil
}
