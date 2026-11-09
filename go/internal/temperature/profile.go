package temperature

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// Sensor describes a native selector object ID, which is not a dropdown index.
type Sensor struct {
	Code  byte   `json:"code"`
	Name  string `json:"name"`
	Curve string `json:"curve"`
}

//go:embed sensor_profiles.json
var sensorProfilesJSON []byte
var sensorProfiles = sync.OnceValues(func() (struct{ Reducer, Gas []Sensor }, error) {
	var m struct {
		SHA          string `json:"exe_sha256"`
		Reducer, Gas []Sensor
	}
	if e := json.Unmarshal(sensorProfilesJSON, &m); e != nil {
		return struct{ Reducer, Gas []Sensor }{}, e
	}
	if m.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(m.Reducer) != 7 || len(m.Gas) != 3 {
		return struct{ Reducer, Gas []Sensor }{}, fmt.Errorf("temperature sensor model mismatch")
	}
	return struct{ Reducer, Gas []Sensor }{m.Reducer, m.Gas}, nil
})

type SensorProfile struct{ Reducer, Gas Sensor }

func SensorChoices() ([]Sensor, []Sensor, error) {
	m, err := sensorProfiles()
	if err != nil {
		return nil, nil, err
	}
	return append([]Sensor(nil), m.Reducer...), append([]Sensor(nil), m.Gas...), nil
}

// SensorSelection resolves the ordinary ECU0x38 record134 byte. Custom gas
// curves and special/unknown object IDs require additional evidence and are not
// assigned a plausible default. This function does not authorize sensor writes.
func SensorSelection(selector uint16) (SensorProfile, error) {
	var out SensorProfile
	if selector > 255 {
		return out, fmt.Errorf("invalid temperature sensor selector")
	}
	var e error
	out.Reducer, e = ReducerSensor(byte(selector) & 31)
	if e != nil {
		return out, e
	}
	out.Gas, e = GasSensor((byte(selector) >> 5) & 7)
	if e != nil {
		return out, e
	}
	return out, nil
}

func ReducerSensor(code byte) (Sensor, error) {
	m, e := sensorProfiles()
	if e != nil {
		return Sensor{}, e
	}
	return findSensor(m.Reducer, code)
}
func GasSensor(code byte) (Sensor, error) {
	m, e := sensorProfiles()
	if e != nil {
		return Sensor{}, e
	}
	return findSensor(m.Gas, code)
}
func findSensor(choices []Sensor, code byte) (Sensor, error) {
	for _, s := range choices {
		if s.Code == code {
			return s, nil
		}
	}
	return Sensor{}, fmt.Errorf("temperature sensor type is not established")
}
