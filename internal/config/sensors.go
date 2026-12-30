package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"encoding/binary"
	"fmt"
	"strconv"
)

type SensorSetup struct {
	Reducer        string         `json:"reducer"`
	Gas            string         `json:"gas"`
	ReducerCode    byte           `json:"reducer_code"`
	GasCode        byte           `json:"gas_code"`
	ReducerOptions []SensorOption `json:"reducer_options"`
	GasOptions     []SensorOption `json:"gas_options"`
}
type SensorOption struct {
	Code byte   `json:"code"`
	Name string `json:"name"`
}

func ordinarySensorSelector(data []byte) (uint16, error) {
	if len(data) != 1 && len(data) != 2 {
		return 0, fmt.Errorf("invalid sensor selector payload")
	}
	n := uint16(data[0])
	if len(data) == 2 {
		n = binary.LittleEndian.Uint16(data)
	}
	if _, err := temperature.SensorSelection(n); err != nil {
		return 0, err
	}
	return n, nil
}

func ReadSensorSetup(doc Document, reads []ReadResult) (SensorSetup, error) {
	v := documentValues(doc)
	f, e := strconv.Atoi(v["Generale.Flag1"])
	if e != nil || !ordinaryFlag1(uint64(f)) || !ordinaryFlag2Text(v["Generale.Flag2"]) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return SensorSetup{}, fmt.Errorf("sensor setup profile is not supported")
	}
	n, e := strconv.ParseUint(v["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e != nil {
		return SensorSetup{}, fmt.Errorf("invalid sensor selector")
	}
	if reads != nil {
		rr := restoreReads(reads)
		flags := rr[Query{3, -1, -1, true}]
		sensor := rr[Query{134, -1, -1, false}]
		if !flags.Available || len(flags.Data) != 4 || !sensor.Available || (len(sensor.Data) != 1 && len(sensor.Data) != 2) {
			return SensorSetup{}, fmt.Errorf("sensor selection is unavailable from this ECU")
		}
		if binary.LittleEndian.Uint16(flags.Data)&^uint16(0x1800) != uint16(f)&^uint16(0x1800) || !ordinaryFlag2(uint64(binary.LittleEndian.Uint16(flags.Data[2:]))) {
			return SensorSetup{}, fmt.Errorf("sensor capability profile changed")
		}
		if sensor.Data[0] != byte(n) || (len(sensor.Data) == 2 && sensor.Data[1] != byte(n>>8)) {
			return SensorSetup{}, fmt.Errorf("sensor evidence does not match this configuration")
		}
	}
	p, e := temperature.SensorSelection(uint16(n))
	if e != nil {
		return SensorSetup{}, e
	}
	out := SensorSetup{Reducer: p.Reducer.Name, Gas: p.Gas.Name, ReducerCode: p.Reducer.Code, GasCode: p.Gas.Code}
	reducer, gas, err := temperature.SensorChoices()
	if err != nil {
		return SensorSetup{}, err
	}
	for _, choice := range reducer {
		out.ReducerOptions = append(out.ReducerOptions, SensorOption{choice.Code, choice.Name})
	}
	for _, choice := range gas {
		out.GasOptions = append(out.GasOptions, SensorOption{choice.Code, choice.Name})
	}
	return out, nil
}
