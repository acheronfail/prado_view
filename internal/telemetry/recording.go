package telemetry

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/temperature"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// RecordingAction distinguishes action evidence from legacy bare snapshots.
// Unknown record types fail closed instead of silently disappearing on export.
func RecordingAction(line []byte) (*InjectorAction, error) {
	var tag struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(line, &tag); err != nil {
		return nil, err
	}
	if tag.Kind == "" {
		return nil, nil
	}
	if tag.Kind != "injector_action" && tag.Kind != "diagnosis_action" && tag.Kind != "fuel_action" && tag.Kind != "bank_action" && tag.Kind != "configuration_action" && tag.Kind != "calibration_action" {
		return nil, fmt.Errorf("unknown recording record %q", tag.Kind)
	}
	var a InjectorAction
	if err := json.Unmarshal(line, &a); err != nil {
		return nil, err
	}
	if a.Time.IsZero() {
		return nil, fmt.Errorf("injector action has no timestamp")
	}
	if tag.Kind == "calibration_action" {
		if err := validateCalibrationAction(a); err != nil {
			return nil, err
		}
		return &a, nil
	}
	if tag.Kind == "configuration_action" {
		levelCapture := a.Operation == "capture_level_empty" || a.Operation == "capture_level_full"
		levelFind := a.Operation == "calibrate_level"
		strategy := a.Operation == "change_strategy" || a.Operation == "reset_map"
		if a.Operation != "changeover" && a.Operation != "restore_configuration" && !levelCapture && !levelFind && !strategy {
			return nil, fmt.Errorf("unknown configuration operation")
		}
		switch a.Result {
		case "prepared", "verified", "unverified", "rejected", "unchanged":
		default:
			return nil, fmt.Errorf("unknown configuration outcome")
		}
		if (a.Result == "prepared" || a.Result == "verified") && a.Backup == "" {
			return nil, fmt.Errorf("configuration action has no backup")
		}
		if (levelFind || strategy) && !a.CompleteConfiguration {
			return nil, fmt.Errorf("configuration operation requires complete configuration verification")
		}
		if levelCapture {
			if a.CompleteConfiguration || len(a.Writes) > 1 || ((a.Result == "prepared" || a.Result == "verified") && len(a.Writes) != 1) {
				return nil, fmt.Errorf("invalid level capture sequence")
			}
			for _, w := range a.Writes {
				raw, e := hex.DecodeString(w.Hex)
				if e != nil || w.Record != 18 || w.Vector || w.Index != nil || w.Column != nil || len(raw) != 2 {
					return nil, fmt.Errorf("invalid level capture word")
				}
			}
		}
		if a.CompleteConfiguration {
			if a.Operation != "restore_configuration" && !levelFind && !strategy {
				return nil, fmt.Errorf("invalid complete configuration action")
			}
			if a.Result == "verified" && (!a.Started || !a.Finalized || !a.Reconnected) {
				return nil, fmt.Errorf("restore did not complete finalisation/reconnect")
			}
			if levelFind && (a.Result == "prepared" || a.Result == "verified") {
				if len(a.Writes) == 0 || a.Writes[len(a.Writes)-1].Record != 18 {
					return nil, fmt.Errorf("level calculation has no final reference clear")
				}
			}
			seen := map[string]bool{}
			for _, w := range a.Writes {
				row, column := -1, -1
				if w.Index != nil {
					row = int(*w.Index)
				}
				if w.Column != nil {
					column = int(*w.Column)
				}
				key := fmt.Sprintf("%d/%d/%d/%t", w.Record, row, column, w.Vector)
				data, e := hex.DecodeString(w.Hex)
				if e != nil || seen[key] {
					return nil, fmt.Errorf("invalid restore write evidence")
				}
				seen[key] = true
				if levelFind && w.Record == 18 {
					if row != -1 || column != -1 || w.Vector || !bytes.Equal(data, []byte{0, 0}) {
						return nil, fmt.Errorf("invalid level clear evidence")
					}
				} else if e = config.ValidateRestoreWrite(protocol.ConfigurationWrite{Record: w.Record, Row: row, Column: column, Vector: w.Vector, Data: data}); e != nil {
					return nil, e
				}
				if a.Result == "verified" && !a.Simulated {
					var back []byte
					for _, p := range a.Parameters {
						pr, pc := -1, -1
						if p.Index != nil {
							pr = int(*p.Index)
						}
						if p.Column != nil {
							pc = int(*p.Column)
						}
						if w.Record == 148 && !w.Vector && (row == 0 || row == 1) && column == -1 && p.Record == 148 && p.Vector && pr == -1 && pc == -1 {
							pair, err := hex.DecodeString(p.Hex)
							if err != nil || len(pair) != 2 {
								return nil, fmt.Errorf("invalid injector type readback evidence")
							}
							back = pair[row : row+1]
						}
						if p.Record == w.Record && p.Vector == w.Vector && row == pr && column == pc {
							back, _ = hex.DecodeString(p.Hex)
						}
					}
					if !w.Acknowledged || !bytes.Equal(data, back) {
						return nil, fmt.Errorf("restore action has no matching readback")
					}
				}
			}
			return &a, nil
		}
		seen := map[uint16]bool{}
		for _, w := range a.Writes {
			data, err := hex.DecodeString(w.Hex)
			if err != nil || seen[w.Record] {
				return nil, fmt.Errorf("invalid configuration write evidence")
			}
			seen[w.Record] = true
			switch w.Record {
			case 18:
				if !levelCapture || w.Vector || w.Index != nil || w.Column != nil || len(data) != 2 {
					return nil, fmt.Errorf("invalid level capture evidence")
				}
			case 16:
				if len(data) != 2 {
					return nil, fmt.Errorf("invalid configuration speed payload")
				}
				if err := (config.Changeover{Speed: uint16(data[0]) | uint16(data[1])<<8}).Validate(); err != nil {
					return nil, err
				}
			case 15:
				if len(data) != 1 || !temperature.ValidDefaultRaw(uint16(data[0])) {
					return nil, fmt.Errorf("invalid reducer-temperature payload")
				}
			case 17:
				if len(data) != 1 || data[0] > 250 {
					return nil, fmt.Errorf("invalid configuration delay payload")
				}
			default:
				return nil, fmt.Errorf("unknown configuration write record")
			}
			if a.Result == "verified" && !a.Simulated {
				var back []byte
				for _, p := range a.Parameters {
					if p.Record == w.Record && !p.Vector {
						back, _ = hex.DecodeString(p.Hex)
					}
				}
				if !w.Acknowledged || !bytes.Equal(data, back) {
					return nil, fmt.Errorf("configuration action has no matching readback")
				}
			}
		}
		return &a, nil
	}
	if tag.Kind == "bank_action" {
		switch a.Operation {
		case "bank_override", "channel_override", "restore", "close", "fuel_changed", "cancelled":
		default:
			return nil, fmt.Errorf("unknown bank operation")
		}
		if a.Operation == "bank_override" && a.Bank != 1 && a.Bank != 2 {
			return nil, fmt.Errorf("unknown ECU bank")
		}
		if a.Operation == "channel_override" {
			valid := false
			for _, id := range Channels {
				if id == a.Channel {
					valid = true
				}
			}
			if !valid {
				return nil, fmt.Errorf("unknown ECU channel")
			}
		}
		if a.Mask > 1023 {
			return nil, fmt.Errorf("invalid bank override mask")
		}
		switch a.Result {
		case "verified", "unverified", "rejected":
		default:
			return nil, fmt.Errorf("unknown bank outcome")
		}
		return &a, nil
	}
	if tag.Kind == "fuel_action" {
		if a.Operation != "fuel_select" && a.Operation != "fuel_pulse_release" {
			return nil, fmt.Errorf("unknown fuel operation")
		}
		if a.Operation == "fuel_select" && a.Fuel != "gas" && a.Fuel != "petrol" {
			return nil, fmt.Errorf("unknown requested fuel")
		}
		switch a.Result {
		case "verified", "unverified", "rejected":
		default:
			return nil, fmt.Errorf("unknown fuel outcome")
		}
		return &a, nil
	}
	if tag.Kind == "diagnosis_action" {
		if a.Operation != "clear_faults" && a.Operation != "reset_emergency_starts" {
			return nil, fmt.Errorf("unknown diagnosis operation")
		}
		switch a.Result {
		case "prepared", "verified", "unverified", "rejected":
		default:
			return nil, fmt.Errorf("unknown diagnosis outcome")
		}
		if a.Result == "prepared" && a.Before == nil {
			return nil, fmt.Errorf("fault clear preparation has no diagnosis evidence")
		}
		if a.Result == "verified" && (a.Before == nil || a.After == nil) {
			return nil, fmt.Errorf("fault clear has no before/after evidence")
		}
		for _, d := range []**Diagnosis{&a.Before, &a.After} {
			if *d != nil {
				decoded, err := DecodeDiagnosis((*d).Parameters)
				if err != nil {
					return nil, fmt.Errorf("fault-clear diagnosis evidence: %w", err)
				}
				*d = decoded
			}
		}
		if a.Operation == "reset_emergency_starts" {
			if err := validateEmergencyStartsAction(a); err != nil {
				return nil, err
			}
		}
		return &a, nil
	}
	switch a.Operation {
	case "start", "restore", "timeout", "close", "rollback", "cancelled", "fuel_changed":
	default:
		return nil, fmt.Errorf("unknown injector operation")
	}
	switch a.Result {
	case "rejected", "verified", "unverified":
	default:
		return nil, fmt.Errorf("unknown injector outcome")
	}
	if a.Mask > 1023 {
		return nil, fmt.Errorf("invalid injector action mask")
	}
	return &a, nil
}
