package config

import "testing"

func TestSensorSetupNamesAndLiveEvidence(t *testing.T) {
	t.Parallel()
	before := temperatureFixture(t)
	doc, _ := OpenDocument(before.Data)
	s, e := ReadSensorSetup(doc, before.Reads)
	if e != nil || s.Reducer != "4k7 Aeb" || s.Gas != "4k7" {
		t.Fatal(s, e)
	}
	for _, record := range []uint16{3, 134} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		if _, e := ReadSensorSetup(doc, reads); e == nil {
			t.Fatal("unavailable selector presented as measured", record)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Record == 134 {
			reads[i].Data = []byte{1}
		}
	}
	if _, e := ReadSensorSetup(doc, reads); e == nil {
		t.Fatal("changed evidence presented as current selector")
	}
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == "Temperatura" && doc[i].Entries[j].Key == "TipoSensoreTemperaturaGas" {
				doc[i].Entries[j].Value = "70"
			}
		}
	}
	s, e = ReadSensorSetup(doc, nil)
	if e != nil || s.Reducer != "2k Atiker" || s.Gas != "10k" {
		t.Fatal("offline selector ID mapping", s, e)
	}
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == "Temperatura" && doc[i].Entries[j].Key == "TipoSensoreTemperaturaGas" {
				doc[i].Entries[j].Value = "255"
			}
		}
	}
	if _, e := ReadSensorSetup(doc, nil); e == nil {
		t.Fatal("unknown selector silently defaulted")
	}
}
