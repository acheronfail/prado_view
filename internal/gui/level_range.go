package gui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/acheronfail/prado_view/internal/acquisition"
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type levelCaptureRequest struct {
	Expected   []byte
	References config.LevelRange
	Operation  string
}

func checkLevelReadback(back config.Readback, refs config.LevelRange) error {
	doc, e := config.OpenDocument(back.Data)
	if e != nil {
		return e
	}
	settings, e := config.ReadLevelSensor(doc, back.Reads)
	if e != nil {
		return e
	}
	if !settings.CanEdit || !settings.Custom || settings.References == nil {
		return fmt.Errorf("level references are unavailable for this sensor")
	}
	if *settings.References != refs {
		return fmt.Errorf("level references changed; read the ECU again")
	}
	return nil
}
func (c *Controller) CaptureLevelRange(ctx context.Context, session string, expected []byte, refs config.LevelRange, operation string) (changeoverApplied, error) {
	if operation != "empty" && operation != "full" {
		return changeoverApplied{}, fmt.Errorf("choose empty or full capture")
	}
	if _, e := refs.Bytes(); e != nil {
		return changeoverApplied{}, e
	}
	result := &configurationResult{name: "PradoView-configuration.ml8", levelCapture: &levelCaptureRequest{expected, refs, operation}}
	if e := c.queueAction(ctx, session, injectorRequest{ctx: ctx, configuration: result, reply: make(chan error, 1)}); e != nil {
		return changeoverApplied{}, e
	}
	source := "ecu"
	c.mu.Lock()
	if c.state.Simulated {
		source = "demo"
	}
	c.mu.Unlock()
	view, e := projectConfiguration(result.data, result.name, source, session, result.reads)
	return changeoverApplied{Configuration: view, Backup: filepath.Base(result.backup), Folder: c.options.ExportDir}, e
}
func (c *Controller) CompareLevelRange(ctx context.Context, session string, target []byte, refs config.LevelRange) (configurationComparison, error) {
	result, e := c.CompareConfiguration(ctx, session, target)
	if e != nil {
		return result, e
	}
	if e = config.ValidateLevelRangeTarget(result.Current.Data, target, refs); e != nil {
		return result, e
	}
	if e = checkLevelReadback(config.Readback{Data: result.Current.Data, Reads: result.Current.reads}, refs); e != nil {
		return result, e
	}
	result.LevelRange = &refs
	result.Comparison.Differences = append(result.Comparison.Differences, config.Difference{Section: "Level calibration", Key: "references", Label: "Empty/full readings", Before: fmt.Sprintf("Empty %d · Full %d", refs.Empty, refs.Full), After: "Cleared", Supported: true})
	result.Comparison.CanRestore = result.Comparison.Blocked == 0 && (result.Current.Source == "demo" || !config.IsDemoConfiguration(target))
	if result.Comparison.CanRestore {
		result.Comparison.Reason = ""
	}
	return result, nil
}

// AEB's .ml8 omits register18. Retain its original word in an explicitly linked,
// synced sidecar before either endpoint capture or FIND is allowed to write.
func (c *Controller) saveLevelReferences(path string, before config.Readback, event telemetry.ECUAction) error {
	var refs *config.LevelRange
	for _, r := range before.Reads {
		if r.Record == 18 && !r.Vector && r.Available {
			v, e := config.DecodeLevelRange(r.Data)
			if e != nil {
				return e
			}
			refs = &v
		}
	}
	if refs == nil {
		return fmt.Errorf("backup is missing level references")
	}
	serial := ""
	for _, p := range event.Parameters {
		if p.Record == 0 && p.Vector {
			serial = p.Hex
		}
	}
	if !event.Simulated {
		raw, e := hex.DecodeString(serial)
		if e != nil || len(raw) == 0 {
			return fmt.Errorf("backup is missing ECU serial number")
		}
	}
	hash := sha256.Sum256(before.Data)
	sidecar := struct {
		Version       int               `json:"version"`
		Time          time.Time         `json:"time"`
		Configuration string            `json:"configuration"`
		SHA256        string            `json:"sha256"`
		Serial        string            `json:"ecu_serial_hex,omitempty"`
		References    config.LevelRange `json:"references"`
		Simulated     bool              `json:"simulated"`
	}{1, time.Now().UTC(), filepath.Base(path), hex.EncodeToString(hash[:]), serial, *refs, event.Simulated}
	data, e := json.MarshalIndent(sidecar, "", "  ")
	if e != nil {
		return e
	}
	_, e = c.saveConfigurationBytes(filepath.Base(path)+".level.json", append(data, '\n'))
	return e
}
func (d *demo) CaptureLevelRange(ctx context.Context, expected []byte, refs config.LevelRange, operation string, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (result acquisition.LevelRangeCapture, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: "capture_level_" + operation, Time: time.Now().UTC(), Result: "rejected", Simulated: true}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		d.actions = append(d.actions, event)
	}()
	if _, err = refs.Capture(operation, 0); err != nil {
		return
	}
	if preserve == nil {
		return result, fmt.Errorf("level capture requires a backup")
	}
	checkMain := func() error {
		if d.last == nil || time.Since(d.last.Time) > 2*time.Second || d.last.Main.RPM == 0 || d.last.Main.StatusRaw&16 != 0 {
			return fmt.Errorf("level capture requires the engine running with gas off")
		}
		if d.check.Mask != 0 {
			return fmt.Errorf("restore injector overrides before capturing a level")
		}
		return nil
	}
	if err = checkMain(); err != nil {
		return
	}
	before, e := d.InspectConfiguration(ctx, "demo.ml8")
	if e != nil {
		return result, e
	}
	cmp, e := config.CompareConfigurations(expected, before.Data)
	if e != nil {
		return result, e
	}
	if len(cmp.Differences) != 0 {
		return result, fmt.Errorf("configuration changed; read the ECU again")
	}
	if err = checkLevelReadback(before, refs); err != nil {
		return
	}
	reading := d.last.Main.LevelRaw
	target, e := refs.Capture(operation, int(reading))
	if e != nil {
		return result, e
	}
	result = acquisition.LevelRangeCapture{Configuration: before, References: target, Reading: reading}
	if target == refs {
		event.Result = "unchanged"
		return
	}
	raw, _ := refs.Bytes()
	event.Parameters = []telemetry.Parameter{{Record: 18, Hex: hex.EncodeToString(raw), Time: event.Time}}
	wanted, _ := target.Bytes()
	prepared := event
	prepared.Result = "prepared"
	prepared.Writes = []telemetry.ActionWrite{{Record: 18, Hex: hex.EncodeToString(wanted), Time: event.Time}}
	result.Backup, err = preserve(before, prepared)
	event.Backup = result.Backup
	if err != nil {
		return
	}
	fresh, e := d.InspectConfiguration(ctx, "demo.ml8")
	if e != nil {
		return result, e
	}
	if err = checkLevelReadback(fresh, refs); err != nil {
		return
	}
	cmp, e = config.CompareConfigurations(before.Data, fresh.Data)
	if e != nil || len(cmp.Differences) != 0 {
		return result, fmt.Errorf("configuration changed during backup")
	}
	if err = checkMain(); err != nil {
		return
	}
	if d.last.Main.LevelRaw != reading {
		return result, fmt.Errorf("level reading changed during backup")
	}
	if err = ctx.Err(); err != nil {
		return
	}
	if d.configuration == nil {
		d.configuration = map[config.Query][]byte{}
	}
	d.configuration[config.Query{Record: 18, Row: -1, Column: -1}] = wanted
	event.WriteAttempted = true
	event.Acknowledged = true
	event.Writes = prepared.Writes
	event.Writes[0].Acknowledged = true
	result.Configuration, err = d.InspectConfiguration(context.WithoutCancel(ctx), "demo.ml8")
	if err != nil {
		return
	}
	if err = checkLevelReadback(result.Configuration, target); err != nil {
		return
	}
	event.Result = "verified"
	return
}
