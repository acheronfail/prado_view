package obd

import (
	"errors"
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
	return DiagnosticCode{Code: code, Meaning: pradoCodes[code]}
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

// J1979 section 6.3 and section 6.7 (K-line): three pairs per message with zero
// padding, no CAN count byte. A short packet is not evidence of zero DTCs.
func decodeCodes(expected *int) decoder {
	return func(r *DiagnosticRead, frames [][]byte) error {
		seen := map[string]bool{}
		padding := false
		for _, data := range frames {
			if len(data) != 6 {
				return errors.New("expected three K-line code pairs per reply")
			}
			for i := 0; i < 6; i += 2 {
				if data[i] == 0 && data[i+1] == 0 {
					padding = true
					continue
				}
				code := diagnosticCode(data[i], data[i+1])
				if padding || seen[code.Code] {
					return errors.New("ambiguous code order or duplicated code")
				}
				seen[code.Code] = true
				r.Codes = append(r.Codes, code)
			}
		}
		if len(frames) > 1 && len(r.Codes) <= 3*(len(frames)-1) {
			return errors.New("unexpected extra code frame")
		}
		if expected != nil && *expected != len(r.Codes) {
			r.Status = "incomplete"
			r.Note = fmt.Sprintf("0101 reported %d stored, 03 returned %d. Check again", *expected, len(r.Codes))
		}
		return nil
	}
}

// Short subsystem descriptions for the 1GR-FE and A340F fault chart in
// RM1017E, pp. 05-22 to 05-29. Applicability varies by market and build.
// Keep codes outside this chart visible, without inferring a failed part.
var pradoCodes = map[string]string{
	"P0010": "Bank 1 intake cam actuator circuit",
	"P0011": "Bank 1 intake timing too advanced",
	"P0012": "Bank 1 intake timing too retarded",
	"P0016": "Bank 1 crank and cam signals disagree",
	"P0018": "Bank 2 crank and cam signals disagree",
	"P0020": "Bank 2 intake cam actuator circuit",
	"P0021": "Bank 2 intake timing too advanced",
	"P0022": "Bank 2 intake timing too retarded",
	"P0031": "B1S1 air/fuel heater low",
	"P0032": "B1S1 air/fuel heater high",
	"P0037": "B1S2 oxygen heater low",
	"P0038": "B1S2 oxygen heater high",
	"P0051": "B2S1 air/fuel heater low",
	"P0052": "B2S1 air/fuel heater high",
	"P0057": "B2S2 oxygen heater low",
	"P0058": "B2S2 oxygen heater high",
	"P0100": "Airflow meter circuit",
	"P0102": "Airflow signal low",
	"P0103": "Airflow signal high",
	"P0110": "Intake temperature circuit",
	"P0112": "Intake temperature signal low",
	"P0113": "Intake temperature signal high",
	"P0115": "Coolant temperature circuit",
	"P0116": "Coolant temperature out of range",
	"P0117": "Coolant temperature signal low",
	"P0118": "Coolant temperature signal high",
	"P0120": "Throttle position circuit A",
	"P0121": "Throttle position A out of range",
	"P0122": "Throttle position A low",
	"P0123": "Throttle position A high",
	"P0136": "B1S2 oxygen signal circuit",
	"P0141": "B1S2 oxygen heater circuit",
	"P0156": "B2S2 oxygen signal circuit",
	"P0161": "B2S2 oxygen heater circuit",
	"P0171": "Bank 1 mixture too lean",
	"P0172": "Bank 1 mixture too rich",
	"P0174": "Bank 2 mixture too lean",
	"P0175": "Bank 2 mixture too rich",
	"P0220": "Throttle position circuit B",
	"P0222": "Throttle position B low",
	"P0223": "Throttle position B high",
	"P0230": "Fuel pump primary control",
	"P0300": "Misfires across cylinders",
	"P0301": "Cylinder 1 misfire",
	"P0302": "Cylinder 2 misfire",
	"P0303": "Cylinder 3 misfire",
	"P0304": "Cylinder 4 misfire",
	"P0305": "Cylinder 5 misfire",
	"P0306": "Cylinder 6 misfire",
	"P0325": "Bank 1 knock signal circuit",
	"P0327": "Bank 1 knock signal low",
	"P0328": "Bank 1 knock signal high",
	"P0330": "Bank 2 knock signal circuit",
	"P0332": "Bank 2 knock signal low",
	"P0333": "Bank 2 knock signal high",
	"P0335": "Crank position circuit",
	"P0339": "Intermittent crank signal",
	"P0340": "Bank 1 cam position circuit",
	"P0341": "Bank 1 cam position out of range",
	"P0345": "Bank 2 cam position circuit",
	"P0346": "Bank 2 cam position out of range",
	"P0351": "Ignition primary circuit A",
	"P0352": "Ignition primary circuit B",
	"P0353": "Ignition primary circuit C",
	"P0354": "Ignition primary circuit D",
	"P0355": "Ignition primary circuit E",
	"P0356": "Ignition primary circuit F",
	"P0420": "Bank 1 catalyst efficiency low",
	"P0430": "Bank 2 catalyst efficiency low",
	"P0443": "EVAP purge valve circuit",
	"P0500": "Vehicle speed signal A",
	"P0503": "Erratic vehicle speed signal A",
	"P0504": "Brake switch signals disagree",
	"P0505": "Idle speed control",
	"P0560": "System voltage fault",
	"P0571": "Brake switch circuit A",
	"P0604": "ECM memory fault",
	"P0606": "ECM processor fault",
	"P0607": "ECM performance fault",
	"P0617": "Starter relay signal high",
	"P0657": "Actuator supply open",
	"P0660": "Intake tuning valve control",
	"P0705": "Transmission range input",
	"P0710": "ATF temperature circuit",
	"P0712": "ATF temperature signal low",
	"P0713": "ATF temperature signal high",
	"P0717": "Transmission input speed missing",
	"P0722": "Transmission output speed missing",
	"P0724": "Brake switch B high",
	"P0741": "Torque converter lock-up performance",
	"P0743": "Torque converter clutch circuit",
	"P0751": "Shift solenoid A performance",
	"P0756": "Shift solenoid B performance",
	"P0850": "Park/neutral input",
	"P0973": "Shift solenoid A low",
	"P0974": "Shift solenoid A high",
	"P0976": "Shift solenoid B low",
	"P0977": "Shift solenoid B high",
	"P1782": "Transfer case low-range switch",
	"P2102": "Throttle motor control low",
	"P2103": "Throttle motor control high",
	"P2111": "Throttle stuck open",
	"P2112": "Throttle stuck closed",
	"P2118": "Throttle motor current out of range",
	"P2119": "Throttle body response out of range",
	"P2120": "Pedal position circuit D",
	"P2121": "Pedal position D out of range",
	"P2122": "Pedal position D low",
	"P2123": "Pedal position D high",
	"P2125": "Pedal position circuit E",
	"P2127": "Pedal position E low",
	"P2128": "Pedal position E high",
	"P2135": "Throttle position signals disagree",
	"P2138": "Pedal position signals disagree",
	"P2195": "B1S1 air/fuel signal stuck lean",
	"P2196": "B1S1 air/fuel signal stuck rich",
	"P2197": "B2S1 air/fuel signal stuck lean",
	"P2198": "B2S1 air/fuel signal stuck rich",
	"P2237": "B1S1 air/fuel pump current open",
	"P2238": "B1S1 air/fuel pump current low",
	"P2239": "B1S1 air/fuel pump current high",
	"P2240": "B2S1 air/fuel pump current open",
	"P2241": "B2S1 air/fuel pump current low",
	"P2242": "B2S1 air/fuel pump current high",
	"P2251": "B1S1 air/fuel reference ground open",
	"P2252": "B1S1 air/fuel reference ground low",
	"P2253": "B1S1 air/fuel reference ground high",
	"P2254": "B2S1 air/fuel reference ground open",
	"P2255": "B2S1 air/fuel reference ground low",
	"P2256": "B2S1 air/fuel reference ground high",
	"P2716": "Pressure solenoid D circuit",
	"P2A00": "B1S1 air/fuel response slow",
	"P2A03": "B2S1 air/fuel response slow",
	"B2799": "Engine immobiliser system",
}
