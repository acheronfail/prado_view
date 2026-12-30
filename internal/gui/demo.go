package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
	"encoding/binary"
	"encoding/hex"
	"math"
	"time"
)

type demo struct {
	configuration   map[config.Query][]byte
	changeover      *config.Changeover
	started         time.Time
	profile         *telemetry.Context
	check           telemetry.InjectorStatus
	actions         []telemetry.InjectorAction
	last            *telemetry.Snapshot
	faults          [5]byte
	emergencyStarts byte
	faultSeeded     bool
	fuelSelection   string
}

func newDemo() *demo {
	return &demo{emergencyStarts: 3, started: time.Now(), profile: &telemetry.Context{Identification: "0038340b", Source: "SIMULATED calibration for demonstration", Parameters: []telemetry.Parameter{
		{Record: 3, Vector: true, Hex: "80248900"}, {Record: 120, Vector: true, Hex: "6400f4016400f40123003a03"}, {Record: 134, Hex: "00"}, {Record: 194, Vector: true, Hex: "7fff07ffc103ff7d3f426000000000000400000000000000000000000000"},
	}}}
}
func (d *demo) Next(ctx context.Context) (telemetry.Snapshot, error) {
	return d.nextAt(ctx, time.Now().UTC())
}
func (d *demo) nextAt(ctx context.Context, now time.Time) (telemetry.Snapshot, error) {
	// Windows wall-clock readings can repeat during rapid control commands.
	// Preserve packet spacing while keeping generated recordings replayable.
	if d.last != nil && !now.After(d.last.Packets[0].Time) {
		now = d.last.Packets[0].Time.Add(time.Nanosecond)
	}
	return d.at(ctx, now)
}
func (d *demo) at(ctx context.Context, now time.Time) (telemetry.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return telemetry.Snapshot{}, err
	}
	t := now.Sub(d.started).Seconds()
	if t >= 10 && !d.faultSeeded {
		d.faults[0] = 1
		d.faultSeeded = true
	}
	tb := uint16(2560)
	main := make([]byte, 30)
	petrol := make([]byte, 16)
	gas := make([]byte, 16)
	rpm := 820 + 150*math.Pow(math.Sin(t/7), 2) + 1000*math.Pow(math.Max(0, math.Sin(t/13)), 6)
	manifold := 420 + 50*math.Sin(t/6)
	// Start at steady idle so the common injector check can be explored before
	// the demo moves on to variable-load/fuel-change examples. This is simulated
	// behaviour, not a model of how any particular engine responds to a check.
	if t < 45 {
		rpm = 900 + 5*math.Sin(t)
		manifold = 420 + 4*math.Sin(t/6)
	}
	p := 2.65 + 0.35*math.Sin(t/6) + 0.12*math.Sin(t/1.7)
	mode := byte(0x90)
	if math.Mod(t, 60) > 45 {
		mode = 0x80
	}
	if math.Mod(t, 60) > 55 {
		mode = 0x88
	}
	if d.fuelSelection == "gas" {
		mode = 0x90
	} else if d.fuelSelection == "petrol" {
		mode = 0x80
	}
	if d.check.State == "active" && ((!d.check.Expires.IsZero() && !now.Before(d.check.Expires)) || mode != 0x90) {
		operation := "timeout"
		if mode != 0x90 {
			operation = "fuel_changed"
		}
		d.restoreCheck(operation, now)
	}
	if t < 45 && d.check.State == "active" {
		rpm -= 25
	}
	binary.LittleEndian.PutUint16(main, uint16(rpm))
	main[3] = 95
	main[11] = mode
	main[12] = 38
	main[13] = 120
	main[16] = 82
	main[19] = 234
	binary.LittleEndian.PutUint16(main[14:], uint16(1180+35*math.Sin(t/9)))
	binary.LittleEndian.PutUint16(main[17:], uint16(manifold))
	for i := 0; i < 8; i++ {
		pv, gv := uint16(0xffff), uint16(0xffff)
		if i != 3 && i != 7 {
			shift := float64(i) * 0.018
			pw := p + shift + 0.035*math.Sin(t*2+float64(i))
			gw := pw*1.58 + 0.055*math.Sin(t+float64(i))
			if i == 5 {
				gw += 0.18 + 0.1*math.Sin(t/4)
			}
			pv = uint16(pw * 1e6 / float64(tb))
			gv = uint16(gw * 1e6 / float64(tb))
		}
		binary.LittleEndian.PutUint16(petrol[2*i:], pv)
		binary.LittleEndian.PutUint16(gas[2*i:], gv)
	}
	mask := uint16(0)
	if d.check.State == "active" && d.check.Kind == "bank" {
		mask = d.check.Mask
		for i := 0; i < 8; i++ {
			if mask&(1<<uint(i)) != 0 {
				binary.LittleEndian.PutUint16(gas[2*i:], 0)
			}
		}
	} else if d.check.State == "active" {
		for i, id := range telemetry.Channels {
			if id == d.check.Channel {
				mask = 1 << uint(i)
				binary.LittleEndian.PutUint16(gas[2*i:], 0)
			}
		}
	}
	binary.LittleEndian.PutUint16(main[6:], binary.LittleEndian.Uint16(gas))
	binary.LittleEndian.PutUint16(main[8:], binary.LittleEndian.Uint16(petrol))
	packets := []telemetry.Packet{{Record: 1, Time: now, Hex: hex.EncodeToString(main)}, {Record: 4, Time: now.Add(time.Millisecond), Hex: hex.EncodeToString(petrol)}, {Record: 5, Time: now.Add(2 * time.Millisecond), Hex: hex.EncodeToString(gas)}}
	s, err := telemetry.DecodePackets(packets, tb, "SIMULATED timebase")
	if err != nil {
		return s, err
	}
	profile := *d.profile
	source := configurationDemoSource{overrides: d.configuration}
	axis, err := source.ReadParameter(telemetry.PressureAxisRecord, -1, -1, true)
	if err != nil {
		return s, err
	}
	profile.Parameters = append(append([]telemetry.Parameter(nil), profile.Parameters...), telemetry.Parameter{
		Record: telemetry.PressureAxisRecord, Vector: true, Hex: hex.EncodeToString(axis),
	})
	err = profile.Apply(&s.Main)
	s.Simulated = true
	s.Context = &profile
	if err == nil {
		zero, two := uint16(0), uint16(2)
		m := make([]byte, 2)
		binary.LittleEndian.PutUint16(m, mask)
		parameters := []telemetry.Parameter{{Record: 29, Vector: true, Time: now, Hex: hex.EncodeToString(d.faults[:])}, {Record: 172, Time: now, Hex: hex.EncodeToString(m)}, {Record: 59, Time: now, Hex: "6801"}, {Record: 86, Index: &zero, Time: now, Hex: "2c01"}, {Record: 60, Time: now, Hex: "8900"}, {Record: 86, Index: &two, Time: now, Hex: "0000"}}
		if d.faults[0]&1 != 0 {
			parameters = append(parameters, telemetry.Parameter{Record: 32, Time: now, Hex: "20"})
		}
		parameters = append(parameters, telemetry.Parameter{Record: 78, Time: now, Hex: hex.EncodeToString([]byte{d.emergencyStarts})})
		s.Diagnosis, err = telemetry.DecodeDiagnosis(parameters)
	}
	d.last = &s
	return s, err
}
func (d *demo) Close() error { d.restoreCheck("close", time.Now().UTC()); return nil }
