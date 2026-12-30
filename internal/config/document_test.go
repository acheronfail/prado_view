package config

import (
	"bytes"
	"testing"
)

func TestOrderedNativeINI(t *testing.T) {
	t.Parallel()
	plain := []byte("[Generale]\r\nCentralina=TEST\r\nN cilindri=6\r\nDescrizAuto=Workshop = test\r\nNoteConfig=\r\n[Iniezione]\r\nPrt0001=7\r\nPrt0000=3\r\n")
	doc, err := ParseDocument(plain)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc) != 2 || doc[1].Entries[0].Key != "Prt0001" || doc[0].Entries[3].Value != "" {
		t.Fatalf("order or empty value lost: %+v", doc)
	}
	written, err := doc.MarshalINI()
	if err != nil || !bytes.Equal(written, plain) {
		t.Fatalf("native INI differs: %q, %v", written, err)
	}
	encoded, err := Encode(written, []byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded, []byte("test"))
	if err != nil || !bytes.Equal(decoded, plain) {
		t.Fatalf("encrypted ordered file differs: %q, %v", decoded, err)
	}
}

func TestOrderedINIRejectsAmbiguity(t *testing.T) {
	t.Parallel()
	base := Section{Name: "Generale", Entries: []Entry{{"Centralina", "TEST"}}}
	for _, doc := range []Document{
		{base, {Name: "generale"}},
		{{Name: "Generale", Entries: []Entry{{"Centralina", "TEST"}, {"centralina", "OTHER"}}}},
		{base, {Name: "Injected]\r\n[Section"}},
		{base, {Name: "Other", Entries: []Entry{{"Key", "value\r\nInjected=1"}}}},
		{base, {Name: "Other", Entries: []Entry{{"Key=Injected", "value"}}}},
		{base, {Name: "Other", Entries: []Entry{{" Key ", "value"}}}},
	} {
		if _, err := doc.MarshalINI(); err == nil {
			t.Fatalf("accepted ambiguous document: %+v", doc)
		}
	}
	if _, err := ParseDocument([]byte("[Generale]\nCentralina=TEST\n")); err == nil {
		t.Fatal("accepted non-native line endings")
	}
}
