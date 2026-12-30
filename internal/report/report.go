// Package report generates a self-contained, offline capture explorer.
package report

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

//go:embed report.html
var document string

func Write(w io.Writer, samples []telemetry.Snapshot) error {
	if len(samples) == 0 {
		return fmt.Errorf("capture is empty")
	}
	for i, s := range samples {
		if s.Time.IsZero() || s.Timebase == 0 {
			return fmt.Errorf("sample %d has no timestamp or timebase", i+1)
		}
		if i > 0 && !s.Time.After(samples[i-1].Time) {
			return fmt.Errorf("timestamps must increase (sample %d)", i+1)
		}
		for _, cs := range [][]telemetry.Cylinder{s.Petrol, s.Gas} {
			for _, c := range cs {
				if c.Milliseconds != nil && (math.IsNaN(*c.Milliseconds) || math.IsInf(*c.Milliseconds, 0)) {
					return fmt.Errorf("invalid timing")
				}
			}
		}
	}
	data, err := json.Marshal(samples)
	if err != nil {
		return err
	}
	t, err := template.New("report").Parse(document)
	if err != nil {
		return err
	}
	return t.Execute(w, struct {
		Data  template.JS
		Count int
		Start string
	}{template.JS(data), len(samples), samples[0].Time.Format(time.RFC3339)})
}
