package config

import "testing"

func TestComponentFileModes(t *testing.T) {
	// Native 8cb244 chooses either 8c8ddc + "%g" or the integer WriteInteger
	// path. These independently inspected examples distinguish those branches.
	pressure := ComponentFormat{true, 2, 65535, false, "ttFormula", []float64{1, 0, 0, 1024}}
	if got, err := pressure.FormatValue(202); err != nil || got != "0.197266" {
		t.Fatalf("legacy engineering value: %q, %v", got, err)
	}
	pressure.OldReadFileMode = false
	if got, err := pressure.FormatValue(202); err != nil || got != "202" {
		t.Fatalf("new raw value: %q, %v", got, err)
	}
	// Masking belongs to ConvertToUser; raw-mode serialization preserves other
	// component bits sharing the same underlying register.
	flags := ComponentFormat{OldReadFileMode: true, Width: 1, Mask: 0x20}
	if got, _ := flags.FormatValue(0xa5); got != "32" {
		t.Fatal(got)
	}
	flags.OldReadFileMode = false
	if got, _ := flags.FormatValue(0xa5); got != "165" {
		t.Fatal(got)
	}
	signed := ComponentFormat{true, 1, 255, true, "ttFormula", []float64{0.05, 0, 0, 1}}
	if got, err := signed.FormatValue(255); err != nil || got != "-0.05" {
		t.Fatalf("signed masked byte: %q, %v", got, err)
	}
}

func TestComponentRefusesUnresolvedConversions(t *testing.T) {
	for _, format := range []ComponentFormat{
		{OldReadFileMode: true, Transformation: "ttCustom"},
		{OldReadFileMode: true, Transformation: "ttFormula", Coefficients: []float64{1}},
		{OldReadFileMode: true, Transformation: "ttFormula", Coefficients: []float64{1, 0, 0, 0}},
		{OldReadFileMode: true, Width: 3},
	} {
		if _, err := format.FormatValue(1); err == nil {
			t.Fatalf("accepted unresolved format %+v", format)
		}
	}
}
