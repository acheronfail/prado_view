package config

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/acheronfail/prado_view/internal/protocol"
)

type nativeFixture struct {
	Transactions []struct {
		Request  string `json:"request_hex"`
		Response string `json:"response_hex"`
	} `json:"transactions"`
	Fields []struct {
		Section string `json:"section"`
		Key     string `json:"key"`
		Value   any    `json:"value"`
	} `json:"expected_native_fields"`
}

type configWire struct {
	replies map[string][]byte
	pending *bytes.Reader
	calls   int
}

func (w *configWire) Write(data []byte) (int, error) {
	if w.pending != nil && w.pending.Len() != 0 {
		return 0, fmt.Errorf("previous reply not consumed")
	}
	response, ok := w.replies[hex.EncodeToString(data)]
	if !ok {
		return 0, fmt.Errorf("request outside native fixture: %x", data)
	}
	frame := append(append([]byte(nil), data...), response...)
	w.pending = bytes.NewReader(frame)
	w.calls++
	return len(data), nil
}
func (w *configWire) Read(data []byte) (int, error) { return w.pending.Read(data) }

func loadNativeFixture(t *testing.T) (nativeFixture, *configWire) {
	t.Helper()
	data, err := os.ReadFile("testdata/native_fields.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture nativeFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	wire := &configWire{replies: map[string][]byte{}}
	for _, tx := range fixture.Transactions {
		response, err := hex.DecodeString(tx.Response)
		if err != nil {
			t.Fatal(err)
		}
		wire.replies[tx.Request] = response
	}
	return fixture, wire
}

func TestNativeConfigurationFieldsAgainstOriginalCode(t *testing.T) {
	t.Parallel()
	fixture, wire := loadNativeFixture(t)
	reader := NewReader(&protocol.Client{Transport: wire, Echo: protocol.EchoFrame}, 0)
	doc, err := ReadNativeFields(context.Background(), reader, "0038340b")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, section := range doc {
		for _, entry := range section.Entries {
			got[section.Name+"."+entry.Key] = entry.Value
		}
	}
	if len(got) != 1787 || len(fixture.Fields) != 1787 {
		t.Fatal("native field coverage changed")
	}
	for _, field := range fixture.Fields {
		want := fmt.Sprint(field.Value)
		if n, ok := field.Value.(float64); ok {
			integer := int64(n)
			if integer >= 0x80000000 {
				integer -= 0x100000000
			}
			want = strconv.FormatInt(integer, 10)
		}
		key := field.Section + "." + field.Key
		if got[key] != want {
			t.Errorf("%s: Go %q, native %q", key, got[key], want)
		}
	}
	// Includes the separately retained native capability vector194.
	if wire.calls != 326 || len(reader.Results()) != 328 {
		t.Fatalf("unexpected wire/local query counts: %d/%d", wire.calls, len(reader.Results()))
	}
	if wire.pending.Len() != 0 {
		t.Fatal("unconsumed protocol data")
	}
}

func TestNativeConfigurationRejectsWrongProfileOrShape(t *testing.T) {
	t.Parallel()
	_, wire := loadNativeFixture(t)
	if _, err := ReadNativeFields(context.Background(), NewReader(nil, 0), "other"); err == nil {
		t.Fatal("unsupported ECU accepted")
	}
	if _, err := ReadNativeFields(context.Background(), NewReader(nil, 1), "0038340b"); err == nil {
		t.Fatal("unverified configuration protocol accepted")
	}
	// Checksum-valid ACK with four bytes instead of the six native calibration
	// words. A successful response must not silently leave the remaining fields
	// at defaults or produce a partially assembled document.
	response := []byte{0x53, 4, 1, 0, 2, 0}
	response = append(response, protocol.Sum(response))
	wire.replies["2878a0"] = response
	doc, err := ReadNativeFields(context.Background(), NewReader(&protocol.Client{Transport: wire, Echo: protocol.EchoFrame}, 0), "0038340b")
	if err == nil || doc != nil || !strings.Contains(err.Error(), "payload length") {
		t.Fatalf("malformed successful reply accepted: %v", err)
	}
}
