package obd

import (
	"fmt"
)

type DiagnosticCode struct {
	Code      string `json:"code"`
	Meaning   string `json:"meaning,omitempty"`
	Flash     int    `json:"flash,omitempty"`
	Candidate bool   `json:"candidate,omitempty"`
}

func troubleCode(a, b byte) string {
	return fmt.Sprintf("%c%02X%02X", "PCBU"[a>>6], a&63, b)
}

func diagnosticCode(a, b byte) DiagnosticCode {
	code := troubleCode(a, b)
	if entry, ok := pradoSRSChart[code]; ok {
		return DiagnosticCode{Code: code, Meaning: entry.name, Flash: entry.flash}
	}
	return DiagnosticCode{Code: code}
}

type srsEntry struct {
	name  string
	flash int
}

// RM990E, 05-1128 to 05-1131. Flash numbers are chart references.
// The app has no way to observe the physical lamp.
var pradoSRSChart = func() map[string]srsEntry {
	chart := map[string]srsEntry{
		"B0121": {"Right buckle switch circuit", 26},
		"B0122": {"Right buckle switch circuit", 26},
		"B0126": {"Left buckle switch circuit", 27},
		"B0127": {"Left buckle switch circuit", 27},
		"B1100": {"Centre airbag controller", 31},
		"B1140": {"Right side impact sensor", 32},
		"B1141": {"Left side impact sensor", 33},
		"B1148": {"Front right impact sensor", 36},
		"B1149": {"Front left impact sensor", 37},
		"B1153": {"Driver’s seat position sensor circuit", 25},
		"B1154": {"Right rear impact sensor", 38},
		"B1155": {"Left rear impact sensor", 39},
	}
	for _, group := range []struct {
		base    int
		circuit string
		flashes [4]int
	}{
		{100, "Driver airbag", [4]int{13, 14, 11, 12}},
		{105, "Passenger airbag", [4]int{53, 54, 51, 52}},
		{110, "Right side airbag", [4]int{43, 44, 41, 42}},
		{115, "Left side airbag", [4]int{47, 48, 45, 46}},
		{130, "Right belt pretensioner", [4]int{63, 64, 61, 62}},
		{135, "Left belt pretensioner", [4]int{73, 74, 71, 72}},
		{1160, "Right curtain airbag", [4]int{83, 84, 81, 82}},
		{1165, "Left curtain airbag", [4]int{87, 88, 85, 86}},
		{1180, "Driver airbag stage 2", [4]int{17, 18, 19, 22}},
		{1185, "Passenger airbag stage 2", [4]int{57, 58, 55, 56}},
	} {
		for i, kind := range []string{"short circuit", "open circuit", "short to ground", "short to supply"} {
			chart[fmt.Sprintf("B%04d", group.base+i)] = srsEntry{group.circuit + " · " + kind, group.flashes[i]}
		}
	}
	return chart
}()
