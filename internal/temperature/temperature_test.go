package temperature

import (
	"encoding/json"
	"os"
	"testing"
)

func TestInverseAndReadbackMatchNativeArithmetic(t *testing.T) {
	b, err := os.ReadFile("testdata/native_inverse.json")
	if err != nil {
		t.Fatal(err)
	}
	var ref struct {
		Hash    string  `json:"exe_sha256"`
		Start   float32 `json:"start_c"`
		Step    float32 `json:"step_c"`
		Raw     []byte  `json:"raw"`
		Display []int   `json:"display_c"`
	}
	if err = json.Unmarshal(b, &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Hash != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(ref.Raw) != 641 || len(ref.Display) != 641 {
		t.Fatal("invalid native fixture")
	}
	for i, want := range ref.Raw {
		c := ref.Start + float32(i)*ref.Step
		raw, err := defaultCurve.inverse(c)
		if err != nil || raw != want {
			t.Fatalf("%v°C: got %d, native %d: %v", c, raw, want, err)
		}
		actual, _, err := DefaultCelsius(raw)
		if err != nil || int(actual) != ref.Display[i] {
			t.Fatal(c, actual, ref.Display[i], err)
		}
	}
}
func TestDefaultThresholdBoundsAndQuantisation(t *testing.T) {
	for _, c := range []int{-41, 121} {
		if _, _, err := EncodeDefault(c); err == nil {
			t.Fatal(c)
		}
	}
	for _, q := range []struct {
		c      int
		raw    byte
		actual int
	}{{-40, 247, -40}, {28, 118, 28}, {30, 113, 30}, {31, 110, 31}, {79, 28, 80}, {120, 9, 120}} {
		raw, actual, err := EncodeDefault(q.c)
		if err != nil || raw != q.raw || actual != q.actual || !ValidDefaultRaw(uint16(raw)) {
			t.Fatal(q, raw, actual, err)
		}
	}
	for _, raw := range []uint16{0, 8, 248, 255, 256} {
		if ValidDefaultRaw(raw) {
			t.Fatal(raw)
		}
	}
}
