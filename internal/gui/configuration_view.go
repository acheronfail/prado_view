package gui

import (
	"context"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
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
	GasTemperatureChangeover *config.GasTemperatureChangeover `json:"gas_temperature_changeover,omitempty"`
	CorrectionMap            *config.CorrectionMap            `json:"correction_map,omitempty"`
	MapFactor                *config.MapFactor                `json:"map_factor,omitempty"`
	ManualCorrections        *config.ManualCorrections        `json:"manual_corrections,omitempty"`
	CalibrationSettings      *config.CalibrationSettings      `json:"calibration_settings,omitempty"`
	InjectionFilter          *config.InjectionFilter          `json:"injection_filter,omitempty"`
	Monofuel                 *config.MonofuelSetup            `json:"monofuel,omitempty"`
	ValvePreactivation       *config.ValvePreactivation       `json:"valve_preactivation,omitempty"`
	Strategy                 *config.StrategySetup            `json:"strategy,omitempty"`
	LevelSensor              *config.LevelSensor              `json:"level_sensor,omitempty"`
	EngineOptions            *config.EngineOptions            `json:"engine_options,omitempty"`
	Heating                  *config.InjectorHeating          `json:"heating,omitempty"`
	EmergencyStarts          *config.EmergencyStartAllowance  `json:"emergency_starts,omitempty"`
	PetrolOperation          *config.PetrolOperation          `json:"petrol_operation,omitempty"`
	ExtraInjections          *config.ExtraInjectionSetup      `json:"extra_injections,omitempty"`
	BankCorrection           *config.BankCorrection           `json:"bank_correction,omitempty"`
	StartStop                *config.StartStopSetup           `json:"start_stop,omitempty"`
	Overlap                  *config.ChangeoverOverlap        `json:"changeover_overlap,omitempty"`
	CylinderTransition       *config.CylinderTransition       `json:"cylinder_transition,omitempty"`
	CalibrationRPM           *uint16                          `json:"calibration_rpm,omitempty"`
	Transients               *config.TransientSetup           `json:"transients,omitempty"`
	Diagnostics              *config.DiagnosticSetup          `json:"diagnostics,omitempty"`
	WarmStart                *config.WarmStartSetup           `json:"warm_start,omitempty"`
	Sensors                  *config.SensorSetup              `json:"sensors,omitempty"`
	Corrections              []config.CorrectionCurve         `json:"corrections,omitempty"`
	Temperature              *config.TemperatureSetup         `json:"temperature,omitempty"`
	TemperatureError         string                           `json:"temperature_error,omitempty"`
	Pressure                 *config.PressureSetup            `json:"pressure,omitempty"`
	PressureError            string                           `json:"pressure_error,omitempty"`
	Injector                 *config.InjectorSetup            `json:"injector,omitempty"`
	InjectorError            string                           `json:"injector_error,omitempty"`
	Engine                   *config.EngineSetup              `json:"engine,omitempty"`
	EngineError              string                           `json:"engine_error,omitempty"`
	Map                      *config.CalibrationMap           `json:"map,omitempty"`
	MapError                 string                           `json:"map_error,omitempty"`
	reads                    []config.ReadResult
	TemperatureOptions       []temperatureOption  `json:"temperature_options,omitempty"`
	Name                     string               `json:"name"`
	Source                   string               `json:"source"`
	Session                  string               `json:"session,omitempty"`
	Time                     time.Time            `json:"time"`
	Groups                   []configurationGroup `json:"groups"`
	Notes                    string               `json:"notes,omitempty"`
	Data                     []byte               `json:"data"`
	Changeover               *config.Changeover   `json:"changeover,omitempty"`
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
	if fileSource && config.IsDemoMarker(values["Sez0000.Prt0001"]) {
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
		number("Gas injectors", "Iniezione.TipoIniettoreSoftware", "", 148, 255, config.InjectorTypeName),
		number("Cylinders", "Arricchimento.TipoIniezione", "", 52, 255, func(n int) string {
			switch n + 1 {
			case 3, 4, 5, 6, 8:
				return strconv.Itoa(n + 1)
			}
			return ""
		}),
	}}
	mode := func(n int) string {
		flags, _ := strconv.ParseUint(values["Generale.Flag1"], 10, 16)
		if flags&256 != 0 {
			return "Monofuel"
		}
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
		if !available(134) || !available(3) {
			return ""
		}
		if _, e := config.ReadSensorSetup(doc, reads); e != nil {
			return ""
		}
		c, e := config.ChangeoverTemperatureCelsius(values)
		if e != nil || c < -40 || c > 120 {
			return ""
		}
		return strconv.Itoa(c)
	})
	changeover.Fields = append(changeover.Fields, temp)
	encoded, err := config.EncodeDocument(doc)
	if err != nil {
		return configurationView{}, err
	}
	if strategy, e := config.ReadInjectionStrategy(doc, reads); e == nil {
		name := strategy.Name
		turbo := "Off"
		if strategy.Turbo {
			turbo = "On"
		}
		vehicle.Fields = append(vehicle.Fields, configurationField{Label: "Injection strategy", Value: &name}, configurationField{Label: "Turbo adaptation", Value: &turbo})
	}
	view := configurationView{Name: filepath.Base(name), Source: source, Session: session, Time: time.Now().UTC(), Groups: []configurationGroup{vehicle, changeover}, Data: encoded, Notes: strings.TrimSpace(values["Generale.NoteConfig"])}
	view.reads = reads
	if factor, e := config.ReadMapFactor(doc, reads); e == nil {
		view.MapFactor = &factor
	}
	if manual, e := config.ReadManualCorrections(doc, reads); e == nil {
		view.ManualCorrections = &manual
	}
	if settings, e := config.ReadCalibrationSettings(doc, reads); e == nil {
		view.CalibrationSettings = &settings
	}
	if filter, e := config.ReadInjectionFilter(doc, reads); e == nil {
		view.InjectionFilter = &filter
	}
	if mono, e := config.ReadMonofuelSetup(doc, reads); e == nil {
		view.Monofuel = &mono
	} else {
		flags, _ := strconv.ParseUint(values["Generale.Flag1"], 10, 16)
		view.Monofuel = &config.MonofuelSetup{Enabled: flags&256 != 0, Values: map[string]float64{}, Raw: map[string]uint16{}}
	}
	if !fileSource {
		for _, read := range reads {
			if read.Record == 150 && read.Available && !read.Vector && read.Row == -1 && read.Column == -1 && len(read.Data) == 2 {
				n := binary.LittleEndian.Uint16(read.Data)
				if text := values["AutoTaratura.GiriAutotaratura"]; text == strconv.Itoa(int(n)) {
					view.CalibrationRPM = &n
				}
			}
		}
	}
	if settings, e := config.ReadTransientSetup(doc, reads); e == nil {
		view.Transients = &settings
	}
	if diagnostics, e := config.ReadDiagnosticSetup(doc, reads); e == nil {
		view.Diagnostics = &diagnostics
	}
	if gas, e := config.ReadGasTemperatureChangeover(doc, reads); e == nil {
		view.GasTemperatureChangeover = &gas
	}
	if warm, e := config.ReadWarmStartSetup(doc, reads); e == nil {
		view.WarmStart = &warm
	}
	if sensors, e := config.ReadSensorSetup(doc, reads); e == nil {
		view.Sensors = &sensors
	}
	view.Corrections = config.ReadCorrectionCurves(doc, reads)
	if settings, e := config.ReadTemperatureSetup(doc, reads); e == nil {
		view.Temperature = &settings
	} else {
		view.TemperatureError = e.Error()
	}
	if pressure, e := config.ReadPressureSetup(doc, reads); e == nil {
		view.Pressure = &pressure
	} else {
		view.PressureError = e.Error()
	}
	if injector, e := config.ReadInjectorSetup(doc, reads); e == nil {
		view.Injector = &injector
	} else {
		view.InjectorError = e.Error()
	}
	if strategy, e := config.ReadStrategySetup(doc, reads); e == nil {
		view.Strategy = &strategy
	}
	if level, e := config.ReadLevelSensor(doc, reads); e == nil {
		view.LevelSensor = &level
	}
	if options, e := config.ReadEngineOptions(doc, reads); e == nil {
		view.EngineOptions = &options
	}
	if valves, e := config.ReadValvePreactivation(doc, reads); e == nil {
		view.ValvePreactivation = &valves
	}
	if heating, e := config.ReadInjectorHeating(doc, reads); e == nil {
		view.Heating = &heating
	}
	if petrol, e := config.ReadPetrolOperation(doc, reads); e == nil {
		view.PetrolOperation = &petrol
	}
	if extra, e := config.ReadExtraInjectionSetup(doc, reads); e == nil {
		view.ExtraInjections = &extra
	}
	if bank, e := config.ReadBankCorrection(doc, reads); e == nil {
		view.BankCorrection = &bank
	}
	if engine, e := config.ReadEngineSetup(doc, reads); e == nil {
		view.Engine = &engine
	} else {
		view.EngineError = e.Error()
	}
	if grid, e := config.ReadCorrectionMap(doc, reads); e == nil {
		view.CorrectionMap = &grid
	}
	if grid, e := config.ReadCalibrationMap(doc, reads); e == nil {
		view.Map = &grid
	} else {
		view.MapError = e.Error()
	}
	if v := strings.TrimSpace(values["Generale.DescrizAuto"]); v != "" {
		view.Name = v
	}
	if settings, e := config.ReadChangeoverSetup(doc, reads); e == nil {
		view.EmergencyStarts = settings.Emergency
		view.Changeover = &config.Changeover{Speed: settings.Speed, Delay: settings.Delay}
		view.CylinderTransition = settings.Transition
		view.Overlap = settings.Overlap
		view.StartStop = settings.StartStop
		if settings.Temperature != nil {
			raw := settings.Temperature.Raw
			view.Changeover.Temperature = &raw
			for _, option := range settings.Temperature.Options {
				view.TemperatureOptions = append(view.TemperatureOptions, temperatureOption{Celsius: option.Celsius, Raw: uint16(option.Raw), Actual: option.Actual})
			}
		}
	}

	return view, nil
}
func (c *Controller) InspectConfiguration(ctx context.Context, session string) (configurationView, error) {
	result := &configurationResult{name: "PradoView-configuration.ml8", inspect: true}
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
type configurationDemoSource struct {
	settings  *config.Changeover
	overrides map[config.Query][]byte
}

func (d configurationDemoSource) ReadParameter(code uint16, row, column int, vector bool) ([]byte, error) {
	if b, ok := d.overrides[config.Query{Record: code, Row: row, Column: column, Vector: vector}]; ok {
		return append([]byte(nil), b...), nil
	}
	if code == 31 && vector && row >= 0 && row < 3 && column == -1 {
		return []byte{255, 0, 0, 17, 34}, nil
	}
	if code == 13 && vector && row >= 0 && row < 2 && column == -1 {
		if row == 0 {
			return []byte{0, 1, 2, 182, 4, 5, 6, 182}, nil
		}
		return []byte{1, 2, 12, 0, 16, 32, 192, 0}, nil
	}
	if code == 235 && vector && row >= 0 && row < 12 && column == -1 {
		// Synthetic values exercise signed display; never use vehicle calibration.
		data := make([]byte, 6)
		for c := range data {
			data[c] = byte(int8((row-5)*2 + c - 3))
		}
		return data, nil
	}
	if code == 47 && vector && row == -1 && column == -1 {
		return []byte{231, 224, 215, 206, 195, 182, 169, 155, 141}, nil
	}
	if code == 117 && !vector && row == -1 && column == -1 {
		return []byte{195}, nil
	}
	if code == 188 && !vector && row == -1 && column == -1 {
		return []byte{129}, nil
	}
	if code == 149 && vector && row >= 0 && row < 4 && column == -1 {
		return []byte{0, 0, 7, 249}, nil
	}
	if code == 143 && vector && row >= 0 && row < 8 && column == -1 {
		data := make([]byte, 4)
		binary.LittleEndian.PutUint16(data, uint16(977+row*39))
		binary.LittleEndian.PutUint16(data[2:], uint16(1100+row*41))
		return data, nil
	}
	if code == 113 && vector && row >= 0 && row < 12 && column == -1 {
		data := make([]byte, 12)
		for c := range data {
			data[c] = byte(10 + row*2 + c)
		}
		return data, nil
	}
	if code == 84 && vector && row >= 0 && row <= 12 && column == -1 {
		data := make([]byte, 12)
		for c := range data {
			data[c] = byte(105 + row*3 + c*2)
		}
		return data, nil
	}
	if row != -1 || column != -1 {
		return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
	}
	switch code {
	case 150:
		if !vector {
			return []byte{32, 3}, nil
		}
	case 144:
		if !vector {
			return []byte{67}, nil
		}
	case 145:
		if vector {
			return []byte{78, 0, 37, 0}, nil
		}
	case 147:
		if !vector {
			return []byte{39, 0}, nil
		}
	case 151:
		if vector {
			return []byte{1, 5, 2}, nil
		}
	case 114:
		if vector {
			data := make([]byte, 24)
			for i := 0; i < 12; i++ {
				binary.LittleEndian.PutUint16(data[i*2:], uint16(200+i*200))
			}
			return data, nil
		}
	case 115:
		if vector {
			return []byte{10, 10, 12, 12, 14, 14, 16, 16, 18, 18, 20, 20}, nil
		}
	case 152:
		if vector {
			data := make([]byte, 16)
			binary.LittleEndian.PutUint16(data[12:], 3906)
			return data, nil
		}
	case 104:
		if vector {
			return []byte{141, 88}, nil
		}
	case 105:
		if vector {
			return []byte{4, 0, 8, 0, 148, 4, 80, 18}, nil
		}
	case 110:
		if !vector {
			return []byte{25}, nil
		}
	case 48:
		if !vector {
			return []byte{196, 9}, nil
		}
	case 98:
		if !vector {
			return []byte{161, 7}, nil
		}
	case 108:
		if !vector {
			return []byte{4}, nil
		}

	case 55, 61:
		if !vector {
			break
		}
		data := make([]byte, 24)
		times := []uint16{781, 977, 1172, 1367, 1758, 2344, 3125, 3906, 4687, 5469, 6250, 7031}
		for i := 0; i < 12; i++ {
			value := uint16((i + 1) * 500)
			if code == 55 {
				value = times[i]
			}
			data[i*2] = byte(value)
			data[i*2+1] = byte(value >> 8)
		}
		return data, nil
	case 42, 92:
		if !vector {
			break
		}
		return []byte{0, 38, 50, 67, 88, 100, 113, 127, 141, 255}, nil
	case 43, 93:
		if !vector {
			break
		}
		if code == 43 {
			return []byte{100, 99, 99, 100, 101, 103, 105, 108, 112}, nil
		}
		return []byte{100, 100, 101, 102, 103, 104, 105, 107, 110}, nil
	case 226:
		if vector {
			return []byte{0, 0, 225, 16, 4, 0, 210, 4}, nil
		}
	case 136:
		if !vector {
			return []byte{100}, nil
		}
	case 22, 106, 109, 116, 137, 180:
		if !vector {
			return []byte{0}, nil
		}
	case 21:
		if !vector {
			return []byte{2}, nil
		}
	case 100:
		if !vector {
			return []byte{40, 35}, nil
		}
	case 18:
		if !vector {
			return []byte{20, 230}, nil
		}
	case 36:
		if !vector {
			return []byte{129}, nil
		}
	case 37:
		if vector {
			return []byte{56, 115, 162, 216}, nil
		}

	case 219:
		if vector {
			return []byte{120, 5, 22, 0, 0, 0, 0, 0, 0, 0, 0, 0}, nil
		}
	case 231:
		if vector {
			return []byte{231, 247, 247, 247}, nil
		}
	case 160:
		if vector {
			return []byte{111, 0, 13, 3, 77, 1, 227, 22}, nil
		}
	case 161:
		if vector {
			return []byte{0, 0, 148, 17}, nil
		}
	case 155:
		if vector {
			return []byte{111, 0, 78, 0, 77, 1}, nil
		}
	case 156:
		if !vector {
			return []byte{13, 3}, nil
		}
	case 192:
		if vector {
			return []byte{0, 0, 0, 0}, nil
		}
	case 195:
		if !vector {
			return []byte{50}, nil
		}
	case 213:
		if !vector {
			return []byte{255}, nil
		}
	case 250:
		if vector {
			return []byte{0, 0, 0xab, 0xcd}, nil
		}
	case 194:
		if !vector {
			break
		}
		data := make([]byte, 30)
		data[6] = 2 | 1 | 128
		data[7] = 32 | 64
		data[8] = 32 | 1 | 2 | 4
		data[15] = 16 // Synthetic full-tank recognition capability.
		data[16] = 4  // Synthetic valve-preactivation capability.
		data[10] = 32
		return data, nil
	case 81:
		if !vector {
			break
		}
		return []byte{247, 5, 247, 0}, nil
	case 28:
		if !vector {
			break
		}
		return []byte{0, 0, 1, 0, 0}, nil
	case 123, 124:
		if !vector {
			break
		}
		values := []int{500, 550, 590, 630, 670, 710, 750, 790, 830, 870, 910, 950, 1000, 1050, 1100}
		if code == 124 {
			values = []int{3420, 2970, 2640, 2310, 1980, 1680, 1380, 1080, 810, 510, 240, 0, -300, -630, -930}
		}
		data := make([]byte, 30)
		for i, v := range values {
			data[2*i] = byte(v)
			data[2*i+1] = byte(v >> 8)
		}
		return data, nil
	case 189:
		if !vector {
			break
		}
		data := make([]byte, 24)
		for i := 0; i < 12; i++ {
			value := uint16(400 + i*30)
			data[2*i] = byte(value)
			data[2*i+1] = byte(value >> 8)
		}
		return data, nil
	case 121:
		return []byte{0, 10}, nil
	case 3:
		return []byte{0x80, 0x24, 0x89, 0}, nil
	case 134:
		return []byte{0, 0}, nil
	case 158:
		if vector {
			return []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}, nil
		}
	case 120:
		return []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}, nil // explicit synthetic factory pressure coefficients
	case 148:
		return []byte{22, 22}, nil
	case 20:
		return []byte{193}, nil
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
	reader := config.NewReader(configurationDemoSource{settings: d.changeover, overrides: d.configuration}, 0)
	doc, err := config.ReadDocument(ctx, reader, "0038340b", name)
	if err != nil {
		return config.Readback{}, err
	}
	if level, e := config.ReadLevelSensor(doc, nil); e == nil && level.CanEdit && level.Custom {
		if _, e = reader.Read(ctx, config.Query{Record: 18, Row: -1, Column: -1}); e != nil {
			return config.Readback{}, e
		}
	}

	for i := range doc {
		if doc[i].Name == "Sez0000" {
			for j := range doc[i].Entries {
				if doc[i].Entries[j].Key == "Prt0001" {
					doc[i].Entries[j].Value = "PradoView demo"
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
	prefix := "PradoView-configuration-"
	if demo {
		prefix = "PradoView-demo-configuration-"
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
