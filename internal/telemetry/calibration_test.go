package telemetry

import (
	"github.com/acheronfail/prado_view/internal/config"
	"math"
	"testing"
)

func TestMAPCapabilitySelectsNativeConversion(t *testing.T) {
	f := config.File{Model: "TEST", Sections: map[string]map[string]string{"Generale": {"Flag1": "9344", "OffsetMapEsterno": "35", "PendenzaMapEsterno": "826"}}}
	m := Main{MAPRaw: 102}
	if err := ApplyConfig(&m, f); err != nil {
		t.Fatal(err)
	}
	if m.CalibratedMAPBar == nil || math.Abs(*m.CalibratedMAPBar-1.687) > 1e-9 {
		t.Fatalf("configured %+v", m)
	}
	f.Sections["Generale"]["Flag1"] = "8"
	delete(f.Sections["Generale"], "PendenzaMapEsterno")
	if err := ApplyConfig(&m, f); err != nil {
		t.Fatal(err)
	}
	if math.Abs(*m.CalibratedMAPBar-1.1) > 1e-9 {
		t.Fatalf("fixed %+v", m)
	}
	f.Sections["Generale"]["Flag1"] = "0"
	if err := ApplyConfig(&m, f); err == nil {
		t.Fatal("accepted missing slope")
	}
}
