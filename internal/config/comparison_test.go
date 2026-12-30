package config

import (
	"github.com/acheronfail/prado_view/internal/protocol"
	"context"
	"testing"
)

func comparisonFixture(t *testing.T) []byte {
	t.Helper()
	_, wire := loadNativeFixture(t)
	r := NewReader(&protocol.Client{Transport: completeWire{wire}, Echo: protocol.EchoFrame}, 0)
	doc, e := ReadDocument(context.Background(), r, "0038340b", "comparison.ml8")
	if e != nil {
		t.Fatal(e)
	}
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == "Accensione-Cambio" {
				switch doc[i].Entries[j].Key {
				case "GiriPerCambio":
					doc[i].Entries[j].Value = "1600"
				case "RitardoMinimoCambio":
					doc[i].Entries[j].Value = "30"
				case "TemperaturaCambio":
					doc[i].Entries[j].Value = "113"
				}
			}
		}
	}
	b, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func mutateConfiguration(t *testing.T, b []byte, section, key, value string) []byte {
	t.Helper()
	doc, e := OpenDocument(b)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for i := range doc {
		if doc[i].Name != section {
			continue
		}
		for j := range doc[i].Entries {
			if doc[i].Entries[j].Key == key {
				doc[i].Entries[j].Value = value
				found = true
			}
		}
	}
	if !found {
		doc = append(doc, Section{Name: section, Entries: []Entry{{Key: key, Value: value}}})
	}
	result, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return result
}
func TestComparisonShowsAllDifferencesAndBlocksPartialRestore(t *testing.T) {
	t.Parallel()
	before := comparisonFixture(t)
	target := mutateConfiguration(t, before, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	c, e := CompareConfigurations(before, target)
	if e != nil || !c.CanRestore || len(c.Differences) != 1 || c.Differences[0].Before != "30 s" || c.Differences[0].After != "31 s" {
		t.Fatal(c, e)
	}
	old, desired, e := RestoreSettings(before, target)
	if e != nil || len(desired.ChangesFrom(old)) != 1 || desired.ChangesFrom(old)[0].Record != 17 {
		t.Fatal(old, desired, e)
	}
	for _, change := range []struct{ section, key, value string }{{"Arricchimento", "TipoIniezione", "4"}, {"Extra", "Unrecognised", "1"}, {"Generale", "NoteConfig", "Changed notes"}} {
		blocked := mutateConfiguration(t, target, change.section, change.key, change.value)
		cmp, e := CompareConfigurations(before, blocked)
		if e != nil || cmp.Blocked != 1 || cmp.CanRestore || len(cmp.Differences) != 2 {
			t.Fatal(cmp, e)
		}
		if _, _, e := RestoreSettings(before, blocked); e == nil {
			t.Fatal("partially restored an unsupported file")
		}
	}
}
func TestComparisonIgnoresOnlyHostMetadataAndFuelRequestBits(t *testing.T) {
	t.Parallel()
	before := comparisonFixture(t)
	target := before
	for key, value := range map[string]string{"Sez0000.Prt0001": "Different producer", "Sez0000.Prt0002": "Different OS", "Generale.NomeConfigurazione": "different.ml8", "Generale.Flag1": "15488"} {
		at := 0
		for key[at] != '.' {
			at++
		}
		target = mutateConfiguration(t, target, key[:at], key[at+1:], value)
	}
	cmp, e := CompareConfigurations(before, target)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal(cmp, e)
	}
	if _, _, e := RestoreSettings(before, target); e == nil {
		t.Fatal("metadata-only load reported a restore without changes")
	}
	alias := mutateConfiguration(t, before, "Accensione-Cambio", "RitardoMinimoCambio", "030")
	if cmp, err := CompareConfigurations(before, alias); err != nil || len(cmp.Differences) != 0 {
		t.Fatal("numeric spelling became an ECU change", cmp, err)
	}
	// Flags other than momentary fuel-control bits must block loading.
	target = mutateConfiguration(t, before, "Generale", "Flag1", "9346")
	cmp, e = CompareConfigurations(before, target)
	if e != nil || cmp.Blocked != 1 {
		t.Fatal(cmp, e)
	}
}
func TestComparisonRetainsRawThresholdDifferencesAndProfileBounds(t *testing.T) {
	t.Parallel()
	before := mutateConfiguration(t, comparisonFixture(t), "Accensione-Cambio", "TemperaturaCambio", "117")
	target := mutateConfiguration(t, before, "Accensione-Cambio", "TemperaturaCambio", "118")
	cmp, e := CompareConfigurations(before, target)
	if e != nil || !cmp.CanRestore || len(cmp.Differences) != 1 || cmp.Differences[0].Detail == "" {
		t.Fatal(cmp, e)
	}
	for _, value := range []string{"0", "256", "invalid"} {
		target = mutateConfiguration(t, before, "Accensione-Cambio", "TemperaturaCambio", value)
		cmp, e = CompareConfigurations(before, target)
		if e != nil || cmp.CanRestore {
			t.Fatal(value, cmp, e)
		}
	}
	if _, e := CompareConfigurations(before, []byte("bad")); e == nil {
		t.Fatal("invalid file accepted")
	}
}
