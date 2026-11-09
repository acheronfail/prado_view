package autocalibration

import (
	"fmt"
	"strings"
)

type FaultError struct{ Status Status }

func (e *FaultError) Error() string {
	var messages []string
	for _, p := range e.Status.Problems() {
		messages = append(messages, p.Message)
	}
	return "Calibration stopped: " + strings.Join(messages, "; ")
}

// Problem describes a calibration condition, not a stored diagnostic trouble
// code. Reading or displaying one must not clear faults, reset the ECU or retry
// calibration. Mask refers to the status buffer's second byte.
type Problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Mask    byte   `json:"mask"`
}

var genericProblems = [...]Problem{
	{"ignition_signal", "Ignition signal missing", 4},
	{"rpm_signal", "RPM signal missing", 8},
	{"reducer_temperature", "Reducer temperature too low", 2},
	{"gas_temperature", "Gas temperature too low", 1},
	{"ecu_reset_requested", "ECU reset requested", 16},
	{"monofuel", "ECU configured for monofuel", 32},
	{"map_sensor", "Check MAP sensor", 64},
}

// Problems follows the native generic message order and retains combined
// conditions. Bit80 nozzle messages require resource selector0x20000, disabled
// in the verified installed product. Keep it numeric with its original detail;
// an ECU detail bit alone does not establish a different product interpretation.
func (s Status) Problems() []Problem {
	var out []Problem
	for _, problem := range genericProblems {
		if s.Faults&problem.Mask != 0 {
			out = append(out, problem)
		}
	}
	if s.Faults&0x80 != 0 {
		out = append(out, Problem{
			Code:    "unclassified",
			Message: fmt.Sprintf("Calibration fault 0x80 (detail 0x%02x)", s.Detail),
			Mask:    0x80,
		})
	}
	return out
}
