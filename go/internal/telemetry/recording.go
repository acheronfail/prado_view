package telemetry

import (
	"aeb.local/client/internal/config"
	"aeb.local/client/internal/temperature"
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
	if tag.Kind != "injector_action" && tag.Kind != "diagnosis_action" && tag.Kind != "fuel_action" && tag.Kind != "bank_action" && tag.Kind != "configuration_action" {
		return nil, fmt.Errorf("unknown recording record %q", tag.Kind)
	}
	var a InjectorAction
	if err := json.Unmarshal(line, &a); err != nil {
		return nil, err
	}
	if a.Time.IsZero() {
		return nil, fmt.Errorf("injector action has no timestamp")
	}
	if tag.Kind == "configuration_action" {
		if a.Operation != "changeover" && a.Operation != "restore_configuration" {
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
		seen := map[uint16]bool{}
		for _, w := range a.Writes {
			data, err := hex.DecodeString(w.Hex)
			if err != nil || seen[w.Record] {
				return nil, fmt.Errorf("invalid configuration write evidence")
			}
			seen[w.Record] = true
			switch w.Record {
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
		if a.Operation != "clear_faults" {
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
