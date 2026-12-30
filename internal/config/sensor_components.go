package config

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/acheronfail/prado_view/internal/temperature"
)

// sensorComponentDependency retains encoded changes that a file-text diff can
// miss. These are arithmetic results, not authorized protocol write commands.
// Legacy0 cannot address vector261; its result still requires extended-protocol
// support and the native component orchestration before it can be applied.
type sensorComponentDependency struct {
	Query         Query
	Before, After []byte
}
type sensorComponentMigration struct {
	Dependencies []sensorComponentDependency
	Unavailable  []Query
}

func sensorComponentChanges(oldSelector, newSelector uint16, reads []ReadResult) (sensorComponentMigration, error) {
	var result sensorComponentMigration
	old, err := temperature.SensorSelection(oldSelector)
	if err != nil {
		return result, err
	}
	next, err := temperature.SensorSelection(newSelector)
	if err != nil {
		return result, err
	}
	if oldSelector == newSelector {
		return result, nil
	}
	rr := restoreReads(reads)
	curves := temperature.LoadCurves()
	add := func(q Query, size int, convert func([]byte) ([]byte, error)) error {
		r, ok := rr[q]
		if !ok || !r.Available {
			result.Unavailable = append(result.Unavailable, q)
			return nil
		}
		if len(r.Data) != size {
			return fmt.Errorf("invalid sensor component record%d payload", q.Record)
		}
		after, e := convert(r.Data)
		if e != nil {
			return e
		}
		if !bytes.Equal(r.Data, after) {
			result.Dependencies = append(result.Dependencies, sensorComponentDependency{q, append([]byte(nil), r.Data...), after})
		}
		return nil
	}
	if old.Reducer.Code != next.Reducer.Code {
		// TAebNumber.GetDouble applies component precision after its old-curve
		// callback. SetDouble clamps to the native0..40 bounds before re-encoding.
		err = add(Query{241, 11, -1, false}, 2, func(raw []byte) ([]byte, error) {
			c, _, e := curves[old.Reducer.Curve].CelsiusWord(binary.LittleEndian.Uint16(raw))
			if e != nil {
				return nil, e
			}
			schema, e := loadComponentSchema()
			if e != nil {
				return nil, e
			}
			c, e = schema.Formats["PreInj_temperaturaGas"].roundEngineering(c)
			if e != nil {
				return nil, e
			}
			if c < 0 {
				c = 0
			}
			if c > 40 {
				c = 40
			}
			encoded, e := curves[next.Reducer.Curve].EncodeCelsius(c)
			return []byte{encoded, 0}, e
		})
		if err != nil {
			return result, err
		}
	}
	if old.Gas.Code != next.Gas.Code {
		err = add(Query{261, -1, -1, true}, 6, func(raw []byte) ([]byte, error) {
			after := make([]byte, len(raw))
			for i, r := range raw {
				c, _, e := curves[old.Gas.Curve].Celsius(r)
				if e != nil {
					return nil, e
				}
				// Native54f8b0 uses this signed rounding branch, including the unusual
				// near-zero interval. Do not substitute math.Round.
				rounded := int(c + 0.5)
				if rounded <= 0 {
					rounded = int(c - 0.5)
				}
				after[i], e = curves[next.Gas.Curve].EncodeCelsius(float64(rounded))
				if e != nil {
					return nil, e
				}
			}
			return after, nil
		})
		if err != nil {
			return result, err
		}
	}
	return result, nil
}
