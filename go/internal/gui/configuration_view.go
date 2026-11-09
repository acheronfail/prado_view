package gui

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aeb.local/client/internal/config"
	"aeb.local/client/internal/protocol"
	"aeb.local/client/internal/telemetry"
	"aeb.local/client/internal/temperature"
)

type configurationField struct {
	Label string  `json:"label"`
	Value *string `json:"value"`
	Unit  string  `json:"unit,omitempty"`
}
type configurationGroup struct {
	Title  string               `json:"title"`
	Fields []configurationField `json:"fields"`
}
type temperatureOption struct {
	Celsius int    `json:"celsius"`
	Raw     uint16 `json:"raw"`
	Actual  int    `json:"actual"`
}
type configurationView struct {
	TemperatureOptions []temperatureOption  `json:"temperature_options,omitempty"`
	Name               string               `json:"name"`
	Source             string               `json:"source"`
	Session            string               `json:"session,omitempty"`
	Time               time.Time            `json:"time"`
	Groups             []configurationGroup `json:"groups"`
	Notes              string               `json:"notes,omitempty"`
	Data               []byte               `json:"data"`
	Changeover         *config.Changeover   `json:"changeover,omitempty"`
}

func projectConfiguration(data []byte, name, source, session string, reads []config.ReadResult) (configurationView, error) {
	doc, err := config.OpenDocument(data)
	if err != nil {
		return configurationView{}, err
	}
	fileSource := source == "file"
	values := map[string]string{}
	for _, s := range doc {
		for _, e := range s.Entries {
			values[s.Name+"."+e.Key] = e.Value
		}
	}
	if fileSource && values["Sez0000.Prt0001"] == "GasScope demo" {
		source = "demo"
	}
	available := func(code uint16) bool {
		if fileSource {
			return true
		}
		for _, r := range reads {
			if r.Record == code && r.Row == -1 && r.Column == -1 {
				return r.Available
			}
		}
		return false
	}
	text := func(label, key string) configurationField {
		v := strings.TrimSpace(values[key])
		var p *string
		if v != "" {
			p = &v
		}
		return configurationField{Label: label, Value: p}
	}
	number := func(label, key, unit string, record uint16, max int, convert func(int) string) configurationField {
		field := configurationField{Label: label, Unit: unit}
		raw, e := strconv.Atoi(values[key])
		if e == nil && raw >= 0 && raw <= max && available(record) {
			v := convert(raw)
			if v != "" {
				field.Value = &v
			}
		}
		return field
	}
	integer := func(n int) string { return strconv.Itoa(n) }
	vehicle := configurationGroup{Title: "Vehicle setup", Fields: []configurationField{
		text("ECU", "Generale.Centralina"), text("Firmware", "Sez0000.Prt0000"),
		number("Fuel", "Generale.Flag1", "", 3, 65535, func(n int) string {
			if n&2 != 0 {
				return "CNG"
			}
			return "LPG"
		}),
		number("Cylinders", "Arricchimento.TipoIniezione", "", 52, 255, func(n int) string {
			switch n + 1 {
			case 3, 4, 5, 6, 8:
				return strconv.Itoa(n + 1)
			}
			return ""
		}),
	}}
	mode := func(n int) string {
		if n == 0 {
			return "Start on gas"
		}
		if n&1 != 0 {
			return "Deceleration"
		}
		return "Acceleration"
	}
	changeover := configurationGroup{Title: "Gas changeover", Fields: []configurationField{
		number("Changeover mode", "Accensione-Cambio.GiriPerCambio", "", 16, 65535, mode),
		number("Engine speed", "Accensione-Cambio.GiriPerCambio", "rpm", 16, 65535, func(n int) string {
			if n == 0 {
				return ""
			}
			return strconv.Itoa(n & 65534)
		}),
		number("Petrol-to-gas delay", "Accensione-Cambio.RitardoMinimoCambio", "s", 17, 255, integer),
	}}
	temp := number("Reducer temperature", "Accensione-Cambio.TemperaturaCambio", "°C", 15, 255, func(n int) string {
		// The recovered profile uses the default curve. Other sensor/custom curves
		// remain unavailable rather than applying this curve to a different system.
		if values["Temperatura.TipoSensoreTemperaturaGas"] != "0" || !available(134) || !available(3) {
			return ""
		}
		flags, e := strconv.Atoi(values["Generale.Flag2"])
		if e != nil || flags&4 != 0 {
			return ""
		}
		v, outside, e := telemetry.DefaultTemperature(byte(n))
		if e != nil || outside {
			return ""
		}
		return strconv.FormatFloat(v, 'f', 0, 64)
	})
	changeover.Fields = append(changeover.Fields, temp)
	encoded, err := config.EncodeDocument(doc)
	if err != nil {
		return configurationView{}, err
	}
	view := configurationView{Name: filepath.Base(name), Source: source, Session: session, Time: time.Now().UTC(), Groups: []configurationGroup{vehicle, changeover}, Data: encoded, Notes: strings.TrimSpace(values["Generale.NoteConfig"])}
	if v := strings.TrimSpace(values["Generale.DescrizAuto"]); v != "" {
		view.Name = v
	}
	if !fileSource {
		if changeover, e := config.ReadChangeover(reads); e == nil && changeover.Speed != 0 {
			view.Changeover = changeover
			if changeover.Temperature != nil {
				for c := -40; c <= 120; c++ {
					raw, actual, e := temperature.EncodeDefault(c)
					if e != nil {
						return configurationView{}, e
					}
					view.TemperatureOptions = append(view.TemperatureOptions, temperatureOption{Celsius: c, Raw: uint16(raw), Actual: actual})
				}
			}
		}
	}
	return view, nil
}
func (c *Controller) InspectConfiguration(ctx context.Context, session string) (configurationView, error) {
	result := &configurationResult{name: "GasScope-configuration.ml8", inspect: true}
	if err := c.queueAction(ctx, session, injectorRequest{ctx: ctx, configuration: result, reply: make(chan error, 1)}); err != nil {
		return configurationView{}, err
	}
	source := "ecu"
	c.mu.Lock()
	if c.state.Simulated {
		source = "demo"
	}
	c.mu.Unlock()
	return projectConfiguration(result.data, result.name, source, session, result.reads)
}

// Demo settings are explicit synthetic replies; no previous vehicle file is used.
type configurationDemoSource struct{ settings *config.Changeover }

func (d configurationDemoSource) ReadParameter(code uint16, row, column int, vector bool) ([]byte, error) {
	if row != -1 || column != -1 {
		return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
	}
	switch code {
	case 121:
		return []byte{0, 10}, nil
	case 3:
		return []byte{0x80, 0x24, 0x89, 0}, nil
	case 134:
		return []byte{0}, nil
	case 52:
		return []byte{5}, nil
	case 16:
		if d.settings != nil {
			return []byte{byte(d.settings.Speed), byte(d.settings.Speed >> 8)}, nil
		}
		return []byte{0xdc, 5}, nil // 1500rpm, acceleration
	case 17:
		if d.settings != nil {
			return []byte{byte(d.settings.Delay)}, nil
		}
		return []byte{20}, nil
	case 15:
		if d.settings != nil && d.settings.Temperature != nil {
			return []byte{byte(*d.settings.Temperature)}, nil
		}
		return []byte{117}, nil
	case 53:
		b := make([]byte, 30)
		copy(b[2:], "Demonstration vehicle")
		return b, nil
	}
	return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
}
func (d *demo) InspectConfiguration(ctx context.Context, name string) (config.Readback, error) {
	reader := config.NewReader(configurationDemoSource{settings: d.changeover}, 0)
	doc, err := config.ReadDocument(ctx, reader, "0038340b", name)
	if err != nil {
		return config.Readback{}, err
	}
	for i := range doc {
		if doc[i].Name == "Sez0000" {
			for j := range doc[i].Entries {
				if doc[i].Entries[j].Key == "Prt0001" {
					doc[i].Entries[j].Value = "GasScope demo"
				}
			}
		}
	}
	b, err := config.EncodeDocument(doc)
	if err != nil {
		return config.Readback{}, err
	}
	return config.Readback{Data: b, Reads: reader.Results()}, nil
}

func (c *Controller) SaveConfigurationCopy(data []byte, demo bool) (string, error) {
	doc, err := config.OpenDocument(data)
	if err != nil {
		return "", err
	}
	data, err = config.EncodeDocument(doc)
	if err != nil {
		return "", err
	}
	prefix := "GasScope-configuration-"
	if demo {
		prefix = "GasScope-demo-configuration-"
	}
	name := prefix + time.Now().Format("2006-01-02_15-04-05.000000000") + ".ml8"
	return c.writeConfigurationCopy(name, data)
}
func (c *Controller) writeConfigurationCopy(name string, data []byte) (string, error) {
	if filepath.Base(name) != name {
		return "", fmt.Errorf("invalid configuration filename")
	}
	return c.saveConfigurationBytes(name, data)
}
