package telemetry

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
)

func TestMainPacketOffsetsAndUnits(t *testing.T) {
	b := make([]byte, 31)
	put := func(i int, v uint16) { binary.LittleEndian.PutUint16(b[i:], v) }
	put(0, 2400)
	b[2] = 51
	put(6, 2000)
	put(8, 1250)
	b[11] = 0xa5
	b[12] = 90
	b[13] = 64
	put(14, 1650)
	b[16] = 80
	put(17, 650)
	b[19] = 200
	b[20] = 0xfb
	b[21] = 102
	put(24, 0xff9c)
	put(28, 1000)
	m, err := DecodeMain(b, 2560)
	if err != nil {
		t.Fatal(err)
	}
	if m.RPM != 2400 || m.GasMS != 5.12 || m.PetrolMS != 3.2 || m.GasPressureBar != 1.65 || m.ManifoldPressureBar != 0.65 || m.Lambda1V != 1 || *m.Lambda2V != 2 || m.CorrectionRaw != -5 {
		t.Fatalf("decoded %+v", m)
	}
	if *m.GasBank2MS != -0.256 || *m.PetrolBank2MS != 2.56 {
		t.Fatalf("bank 2 %+v", m)
	}
	for _, length := range []int{0, 19} {
		if _, err := DecodeMain(b[:length], 2560); err == nil {
			t.Fatal("accepted truncated packet")
		}
	}
	if _, err := DecodeMain(b, 0); err == nil {
		t.Fatal("accepted zero timebase")
	}
}

func TestNativeFuelImagePriority(t *testing.T) {
	for status, want := range map[byte]string{0: "inactive", 0x10: "inactive", 0x80: "petrol", 0x88: "waiting", 0x90: "gas", 0x98: "gas"} {
		if got := FuelMode(status); got != want {
			t.Fatalf("%02x: %s, want %s", status, got, want)
		}
	}
}

func TestCylinderMappingSentinelAndScale(t *testing.T) {
	b := make([]byte, 40)
	for i := 0; i < 10; i++ {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(1000+i*100))
	}
	binary.LittleEndian.PutUint16(b[4:], 0xffff)
	cs, err := DecodeCylinders(b, 2560)
	if err != nil {
		t.Fatal(err)
	}
	if cs[0].Channel != "A" || *cs[0].Milliseconds != 2.56 || cs[2].Milliseconds != nil || cs[9].Channel != "L" || *cs[9].Milliseconds != 4.864 {
		t.Fatalf("channels %+v", cs)
	}
	if cs[4].DisplayGroup != 2 || cs[4].DisplayChannel != "A" || cs[8].DisplayGroup != 1 || cs[8].DisplayChannel != "E" || cs[9].DisplayGroup != 2 || cs[9].DisplayChannel != "E" {
		t.Fatalf("display groups %+v", cs)
	}
	// A changed ECU timebase must change the engineering units, not the raw values.
	cs, err = DecodeCylinders(b, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if *cs[0].Milliseconds != 4 {
		t.Fatalf("scale %v", cs[0])
	}
}

func TestStatisticsExcludeUnavailableNotZero(t *testing.T) {
	a, b := 0.0, 4.0
	s := Summarize([]Cylinder{{Milliseconds: &a}, {Milliseconds: &b}, {}})
	if s.Count != 2 || s.Mean != 2 || s.Spread != 4 || s.CVPercent == nil || math.Abs(*s.CVPercent-100) > 1e-9 {
		t.Fatalf("stats %+v", s)
	}
}

func TestPacketSetValidation(t *testing.T) {
	p := Packet{Record: 4, Time: time.Now(), Hex: "0000000000000000000000000000000000000000"}
	if _, err := DecodePackets([]Packet{p}, 2560, "test"); err == nil {
		t.Fatal("accepted missing packets")
	}
	if _, err := DecodePackets([]Packet{p, p}, 2560, "test"); err == nil {
		t.Fatal("accepted duplicate packets")
	}
}

func TestCatalogConversionAndCustomCallback(t *testing.T) {
	f, err := FindField("AutoCalDM.PETR_INJ_TBP")
	if err != nil {
		t.Fatal(err)
	}
	v, err := DecodeField(f, []byte{0, 3, 0, 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Values) != 2 || v.Values[0] != 1.5 || v.Values[1] != 2 {
		t.Fatalf("formula %+v", v)
	}
	f, err = FindField("StreamDati.TInjBenz")
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 20)
	b[8] = 0xe8
	b[9] = 3
	v, err = DecodeField(f, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Values) != 0 || v.Raw[0] != 1000 || v.UnresolvedCallback != "TInjBenzConvertToUser" {
		t.Fatalf("custom callback %+v", v)
	}
}

func TestCapturedEightSlotSixChannelLayout(t *testing.T) {
	// PRADO engine-off response: A/B/C and E/F/G are present, D/H unavailable;
	// I/L are not transmitted at all. Available zero timings stay zero.
	payload := []byte{0, 0, 0, 0, 0, 0, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0xff, 0xff}
	cs, err := DecodeCylinders(payload, 2560)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{0, 1, 2, 4, 5, 6} {
		if cs[i].Raw == nil || cs[i].Milliseconds == nil || *cs[i].Milliseconds != 0 {
			t.Fatalf("missing channel %s", cs[i].Channel)
		}
	}
	for _, i := range []int{3, 7} {
		if cs[i].Raw == nil || *cs[i].Raw != 0xffff || cs[i].Milliseconds != nil {
			t.Fatalf("bad sentinel %s", cs[i].Channel)
		}
	}
	for _, i := range []int{8, 9} {
		if cs[i].Raw != nil || cs[i].Milliseconds != nil {
			t.Fatalf("invented tail channel %s", cs[i].Channel)
		}
	}
}
