package gui

import (
	"aeb.local/client/internal/config"
	"testing"
)

func TestCorrectionMapProjectionRequiresEveryLiveRow(t *testing.T) {
	r := configurationFixture(t)
	live, e := projectConfiguration(r.Data, "live.ml8", "ecu", "test", r.Reads)
	if e != nil || live.CorrectionMap == nil {
		t.Fatal("missing supported correction view", e)
	}
	if live.CorrectionMap.Values[0][0] != -13 || live.CorrectionMap.RPM[0] != 750 {
		t.Fatal("synthetic signed map or paired headings lost", live.CorrectionMap)
	}
	for row := 0; row < 12; row++ {
		reads := append([]config.ReadResult(nil), r.Reads...)
		for i := range reads {
			if reads[i].Record == 235 && reads[i].Row == row {
				reads[i].Available = false
			}
		}
		got, e := projectConfiguration(r.Data, "live.ml8", "ecu", "test", reads)
		if e != nil || got.CorrectionMap != nil || got.Map == nil {
			t.Fatal("missing row appeared live or hid K map", row, e)
		}
	}
	file, e := projectConfiguration(r.Data, "saved.ml8", "file", "", nil)
	if e != nil || file.CorrectionMap == nil || file.CorrectionMap.Values[0][0] != -13 {
		t.Fatal("saved signed map lost", e)
	}
}
