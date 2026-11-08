package gui

import (
	"aeb.local/client/internal/telemetry"
	"context"
	"encoding/binary"
	"encoding/hex"
	"math"
	"time"
)

type demo struct {
	started time.Time
	profile *telemetry.Context
}

func newDemo() *demo {
	return &demo{started: time.Now(), profile: &telemetry.Context{Identification: "0038340b", Source: "SIMULATED calibration for demonstration", Parameters: []telemetry.Parameter{
		{Record: 3, Vector: true, Hex: "80248900"}, {Record: 120, Vector: true, Hex: "6400f4016400f40123003a03"}, {Record: 134, Hex: "00"}, {Record: 194, Vector: true, Hex: "7fff07ffc103ff7d3f426000000000000000000000000000000000000000"},
	}}}
}
func (d *demo) Next(ctx context.Context) (telemetry.Snapshot, error) {
	return d.at(ctx, time.Now().UTC())
}
func (d *demo) at(ctx context.Context, now time.Time) (telemetry.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return telemetry.Snapshot{}, err
	}
	t := now.Sub(d.started).Seconds()
	tb := uint16(2560)
	main := make([]byte, 30)
	petrol := make([]byte, 16)
	gas := make([]byte, 16)
	rpm := 820 + 150*math.Pow(math.Sin(t/7), 2) + 1000*math.Pow(math.Max(0, math.Sin(t/13)), 6)
	p := 2.65 + 0.35*math.Sin(t/6) + 0.12*math.Sin(t/1.7)
	mode := byte(0x90)
	if math.Mod(t, 60) > 45 {
		mode = 0x80
	}
	if math.Mod(t, 60) > 55 {
		mode = 0x88
	}
	binary.LittleEndian.PutUint16(main, uint16(rpm))
	main[3] = 95
	main[11] = mode
	main[12] = 38
	main[16] = 82
	main[19] = 234
	binary.LittleEndian.PutUint16(main[14:], uint16(1180+35*math.Sin(t/9)))
	binary.LittleEndian.PutUint16(main[17:], uint16(420+50*math.Sin(t/6)))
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
	binary.LittleEndian.PutUint16(main[6:], binary.LittleEndian.Uint16(gas))
	binary.LittleEndian.PutUint16(main[8:], binary.LittleEndian.Uint16(petrol))
	packets := []telemetry.Packet{{Record: 1, Time: now, Hex: hex.EncodeToString(main)}, {Record: 4, Time: now.Add(time.Millisecond), Hex: hex.EncodeToString(petrol)}, {Record: 5, Time: now.Add(2 * time.Millisecond), Hex: hex.EncodeToString(gas)}}
	s, err := telemetry.DecodePackets(packets, tb, "SIMULATED timebase")
	if err != nil {
		return s, err
	}
	err = d.profile.Apply(&s.Main)
	s.Simulated = true
	s.Context = d.profile
	return s, err
}
func (d *demo) Close() error { return nil }
