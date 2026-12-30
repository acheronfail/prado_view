package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type changeoverApplied struct {
	Configuration configurationView `json:"configuration"`
	Backup        string            `json:"backup"`
	Folder        string            `json:"folder"`
}

func (c *Controller) ApplyChangeover(ctx context.Context, session string, expected, desired config.Changeover) (changeoverApplied, error) {
	if err := desired.Validate(); err != nil {
		return changeoverApplied{}, err
	}
	result := &configurationResult{name: "PradoView-configuration.ml8", expected: &expected, desired: &desired}
	err := c.queueAction(ctx, session, injectorRequest{ctx: ctx, configuration: result, reply: make(chan error, 1)})
	if err != nil {
		// queueAction may return on cancellation while the owner is still finishing
		// readback. Do not inspect its mutable result on this path.
		return changeoverApplied{}, err
	}
	source := "ecu"
	c.mu.Lock()
	if c.state.Simulated {
		source = "demo"
	}
	c.mu.Unlock()
	view, err := projectConfiguration(result.data, result.name, source, session, result.reads)
	return changeoverApplied{Configuration: view, Backup: filepath.Base(result.backup), Folder: c.options.ExportDir}, err
}
func (d *demo) ApplyChangeover(ctx context.Context, expected, desired config.Changeover, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: "changeover", Time: time.Now().UTC(), Result: "rejected", Simulated: true}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		d.actions = append(d.actions, event)
	}()
	if err = ctx.Err(); err != nil {
		return
	}
	if err = desired.Validate(); err != nil {
		return
	}
	before, e := d.InspectConfiguration(ctx, "demo.ml8")
	if e != nil {
		err = e
		return
	}
	doc, e := config.OpenDocument(before.Data)
	if e != nil {
		return result, e
	}
	if e = config.CheckConfigurationEditing(doc); e != nil {
		return result, e
	}
	old, e := config.ReadChangeover(before.Reads)
	if e != nil {
		err = e
		return
	}
	if !expected.Matches(*old) {
		err = fmt.Errorf("ECU settings changed; read the ECU again before applying")
		return
	}
	if desired.Matches(*old) {
		event.Result = "unchanged"
		result = before
		return
	}
	if desired.Temperature != nil && expected.Temperature == nil {
		err = fmt.Errorf("read the reducer temperature before editing it")
		return
	}
	if d.check.Mask != 0 {
		err = fmt.Errorf("restore injector overrides before applying")
		return
	}
	if preserve == nil {
		err = fmt.Errorf("configuration changes require a saved backup")
		return
	}
	prepared := event
	prepared.Result = "prepared"
	event.Backup, err = preserve(before, prepared)
	if err != nil {
		return
	}
	if err = ctx.Err(); err != nil {
		return
	}
	if desired.Temperature == nil {
		desired.Temperature = old.Temperature
	}
	d.changeover = &desired
	for _, record := range []uint16{15, 16, 17} {
		delete(d.configuration, config.Query{Record: record, Row: -1, Column: -1})
	}
	event.WriteAttempted = true
	event.Acknowledged = true
	result, err = d.InspectConfiguration(ctx, "demo.ml8")
	if err == nil {
		event.Result = "verified"
	}
	return
}
