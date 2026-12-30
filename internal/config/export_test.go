package config

import (
	"context"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/acheronfail/prado_view/internal/protocol"
)

type completeWire struct{ *configWire }

func (w completeWire) Write(data []byte) (int, error) {
	key := hex.EncodeToString(data)
	if _, ok := w.replies[key]; !ok {
		w.replies[key] = []byte{0xca, 1, 0x10, 0xdb}
	}
	return w.configWire.Write(data)
}
func TestCompleteConfigurationFile(t *testing.T) {
	t.Parallel()
	_, fixture := loadNativeFixture(t)
	reader := NewReader(&protocol.Client{Transport: completeWire{fixture}, Echo: protocol.EchoFrame}, 0)
	doc, err := ReadDocument(context.Background(), reader, "0038340b", "PradoView test.ml8")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, section := range doc {
		count += len(section.Entries)
		if section.Name == "AutoCal_2" {
			t.Fatal("stale host module variant selected")
		}
	}
	if count != 2340 {
		t.Fatalf("complete native/default component coverage: %d", count)
	}
	encoded, err := EncodeDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(encoded), "ENCRYPTED_MLTP_FILE\r\n") {
		t.Fatal("missing native header")
	}
	plain, err := Decode(encoded, compatibleFileKey[:])
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(plain)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Model != "MODELLO_2568D" || parsed.Description != "CONFIG TEST" || parsed.Sections["Generale"]["NomeConfigurazione"] != "PradoView test.ml8" {
		t.Fatal("metadata diverged")
	}
	if len(parsed.Sections["AutoCal"]) != 81 {
		t.Fatal("wrong native default module shape")
	}
	if _, err := ParseDocument(plain); err != nil {
		t.Fatal(err)
	}
}
