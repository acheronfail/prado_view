package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestHeatingParametersMatchNativeHandlersAndRoles(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/heating_parameters_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA   string `json:"exe_sha256"`
		Roles []struct {
			Min float64 `json:"legacy_min"`
			Max float64 `json:"legacy_max"`
		} `json:"role_bounds"`
		Visibility []struct {
			Role     int  `json:"role_index"`
			Software int  `json:"software_type"`
			Visible  bool `json:"peak_visible"`
		} `json:"pulse_visibility"`
		Profiles []struct {
			Gas, Record, Index int
			Values             [][3]float64
		}
	}
	if e = json.Unmarshal(raw, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Profiles) != 9 || len(proof.Roles) != 3 || len(proof.Visibility) != 6 {
		t.Fatal("native proof", e)
	}
	if proof.Roles[0].Min != 0 || proof.Roles[1].Min != -20 || proof.Roles[2].Min != -20 {
		t.Fatal("access-level limits")
	}
	for _, v := range proof.Visibility {
		if v.Visible != (v.Role == 2 && v.Software != 0) {
			t.Fatal("native peak visibility", v)
		}
	}
	before, _ := heatingFixture(t)
	base := mutateConfiguration(t, before.Data, "Iniezione", "TipoIniettoreSoftware", "22")
	base = mutateConfiguration(t, base, "Iniezione", "Prt00080", "141")
	count := 0
	for _, p := range proof.Profiles {
		data := mutateConfiguration(t, base, "Temperatura", "TipoSensoreTemperaturaGas", strconv.Itoa(p.Gas<<5))
		for _, row := range p.Values {
			count++
			wanted := int(row[0])
			edit := HeatingEdit{}
			key := ""
			if p.Record == 231 {
				edit.Temperature = &wanted
				key = "Iniezione.Prt00080"
			} else {
				if row[1] != row[0] || row[2] != row[0] {
					t.Fatal("nonidentity pulse conversion")
				}
				if p.Index == 0 {
					edit.Peak = &wanted
					key = "Iniezione.Prt00070"
				} else {
					edit.Period = &wanted
					key = "Iniezione.Prt00071"
				}
				if wanted != 0 && wanted != 1 && wanted != 21 && wanted != 22 && wanted != 23 && wanted != 24 && wanted != 25 && wanted != 9999 && wanted != 10000 {
					continue
				}
			}
			expectedRaw := int(row[1])
			if p.Record == 231 {
				curve, err := changeoverCurve(documentValues(mustDoc(t, data)))
				if err != nil {
					t.Fatal(err)
				}
				raw, err := curve.EncodeCelsius(float64(wanted))
				if err != nil || int(raw) != expectedRaw {
					t.Fatal("native inverse mismatch", p.Gas, wanted, raw, row, err)
				}
				current, err := ReadInjectorHeating(mustDoc(t, data), nil)
				if err != nil {
					t.Fatal(err)
				}
				if current.TemperatureCelsius != nil && int(*current.TemperatureCelsius) == wanted {
					expectedRaw = 141
				}
			}
			target, e := EditHeatingSettings(data, edit)
			if e != nil {
				t.Fatal(p.Gas, p.Record, wanted, e)
			}
			v := documentValues(mustDoc(t, target))
			if v[key] != strconv.Itoa(expectedRaw) {
				t.Fatal("native mismatch", p.Gas, p.Record, wanted, v[key], row)
			}
			for k, n := range documentValues(mustDoc(t, data)) {
				if k != key && k != "Generale.Ufficiale" && v[k] != n {
					t.Fatal("unrelated data changed", k)
				}
			}
		}
	}
	if count != 30231 {
		t.Fatal("incomplete cases", count)
	}
}
func TestHeatingParametersReviewAndCapabilityBoundaries(t *testing.T) {
	t.Parallel()
	before, source := heatingFixture(t)
	source[Query{148, -1, -1, true}] = []byte{22, 22}
	before = restoreReadback(t, source)
	enabled := true
	temp, peak, period := 25, 1600, 23
	edit := HeatingEdit{Enabled: &enabled, Temperature: &temp, Peak: &peak, Period: &period}
	target, e := EditHeatingSettings(before.Data, edit)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareHeatingConfigurations(before.Data, target, before.Reads, edit)
	if e != nil || !cmp.CanRestore {
		t.Fatal("review", e, cmp)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Differences {
		labels[d.Label] = true
	}
	for _, label := range []string{"Injector heating", "Heating temperature", "Heating peak duration", "Heating pulse period"} {
		if !labels[label] {
			t.Fatal("missing review", label)
		}
	}
	plan, e := PlanHeatingRestore(before, target, edit)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, source)
	cmp, e = CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("readback", e, cmp)
	}
	original, e := PlanRestore(after, before.Data)
	if e != nil {
		t.Fatal("original backup", e)
	}
	for _, w := range original.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	restored := restoreReadback(t, source)
	cmp, e = CompareRestoreConfigurations(restored.Data, before.Data, restored.Reads)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("return original", e, cmp)
	}
	for _, q := range []Query{{194, -1, -1, true}, {219, -1, -1, true}, {231, -1, -1, true}, {148, -1, -1, true}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Available = false
			}
		}
		if _, e := CompareHeatingConfigurations(before.Data, target, reads, edit); e == nil {
			t.Fatal("unavailable prerequisite accepted", q)
		}
	}
	for _, byteIndex := range []int{6, 10} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query.Record == 194 {
				reads[i].Data = bytes.Clone(reads[i].Data)
				if byteIndex == 6 {
					reads[i].Data[6] = 0
				} else {
					reads[i].Data[10] |= 2
				}
			}
		}
		if _, e := CompareHeatingConfigurations(before.Data, target, reads, edit); e == nil {
			t.Fatal("unsupported heating profile accepted", byteIndex)
		}
	}
	mixed := mutateConfiguration(t, target, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	if e := ValidateHeatingTarget(before.Data, mixed, edit); e == nil {
		t.Fatal("mixed edit accepted")
	}
	same := false
	out, e := EditHeatingSettings(before.Data, HeatingEdit{Enabled: &same})
	if e != nil || !bytes.Equal(out, before.Data) {
		t.Fatal("no-op changed parameters", e)
	}
	for _, bad := range []HeatingEdit{{}, {Temperature: func() *int { n := -21; return &n }()}, {Temperature: func() *int { n := 51; return &n }()}, {Peak: func() *int { n := 10001; return &n }()}, {Period: func() *int { n := 20; return &n }()}} {
		if _, e := EditHeatingSettings(before.Data, bad); e == nil {
			t.Fatal("invalid edit accepted")
		}
	}
}
