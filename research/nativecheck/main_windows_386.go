// Offline differential check: map the researched EXE as inert data, relocate
// it, then invoke established pure arithmetic and capability routines.
// No entry point, initializer, imports, GUI or serial functions are executed.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func evaluate(target, trunc, raw uint32) int64
func convertCallback(target, object, raw uint32) float64
func feature(target, object, index uint32) uint32
func inverseTemperature(target uint32, temperature float32) uint32

func main() {
	if len(os.Args) != 3 {
		panic("usage: nativecheck EXE sensor_curves.json")
	}
	b, err := os.ReadFile(os.Args[1])
	check(err)
	hash := fmt.Sprintf("%x", sha256.Sum256(b))
	if hash != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		panic("unsupported EXE")
	}
	f, err := pe.NewFile(bytes.NewReader(b))
	check(err)
	h := f.OptionalHeader.(*pe.OptionalHeader32)
	base, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("VirtualAlloc").Call(0, uintptr(h.SizeOfImage), 0x3000, 0x40)
	if base == 0 {
		panic(e)
	}
	image := unsafe.Slice((*byte)(unsafe.Pointer(base)), int(h.SizeOfImage))
	copy(image, b[:h.SizeOfHeaders])
	for _, s := range f.Sections {
		data, err := s.Data()
		check(err)
		copy(image[s.VirtualAddress:], data)
	}
	delta := uint32(base) - h.ImageBase
	r := h.DataDirectory[5]
	for pos := r.VirtualAddress; pos < r.VirtualAddress+r.Size; {
		page := binary.LittleEndian.Uint32(image[pos:])
		size := binary.LittleEndian.Uint32(image[pos+4:])
		if size < 8 || pos+size > r.VirtualAddress+r.Size {
			panic("bad relocation block")
		}
		for i := pos + 8; i < pos+size; i += 2 {
			entry := binary.LittleEndian.Uint16(image[i:])
			kind := entry >> 12
			if kind == 0 {
				continue
			}
			if kind != 3 {
				panic("unsupported relocation")
			}
			address := page + uint32(entry&4095)
			binary.LittleEndian.PutUint32(image[address:], binary.LittleEndian.Uint32(image[address:])+delta)
		}
		pos += size
	}
	var tables struct {
		Curves map[string]struct {
			ADC  []int `json:"adc"`
			Base int   `json:"base_c"`
			Step int   `json:"step_c"`
		} `json:"curves"`
	}
	tableBytes, err := os.ReadFile(os.Args[2])
	check(err)
	check(json.Unmarshal(tableBytes, &tables))
	word := func(va uint32, v int) { binary.LittleEndian.PutUint32(image[va-h.ImageBase:], uint32(v)) }
	results := map[string]map[string][]int64{}
	for name, curve := range tables.Curves {
		results[name] = map[string][]int64{}
		for _, gas := range []bool{false, true} {
			array, count, temp, step, entry := uint32(0xb8f240), uint32(0xc3060c), uint32(0xc30610), uint32(0xc30614), uint32(0x4f61f8)
			kind := "reducer"
			if gas {
				array = 0xb8f308
				count = 0xc30620
				temp = 0xc30624
				step = 0xc30628
				entry = 0x4f6454
				kind = "gas"
			}
			word(count, len(curve.ADC))
			word(temp, curve.Base)
			word(step, curve.Step)
			for i, v := range curve.ADC {
				word(array+uint32(4*i), v)
			}
			for raw := 0; raw < 256; raw++ {
				results[name][kind] = append(results[name][kind], evaluate(entry+delta, 0xad711c+delta, uint32(raw)))
			}
		}
	}
	// Native default-curve inverse 4f65c0, including float32 staging and
	// truncation. Quarter-degree inputs exercise interpolation between knots.
	curve := tables.Curves["default"]
	word(0xc30620, len(curve.ADC))
	word(0xc30624, curve.Base)
	word(0xc30628, curve.Step)
	for i, v := range curve.ADC {
		word(0xb8f308+uint32(4*i), v)
	}
	var inverse []uint32
	var inverseDisplay []int64
	for quarter := -160; quarter <= 480; quarter++ {
		raw := inverseTemperature(0x4f65c0+delta, float32(quarter)/4)
		inverse = append(inverse, raw)
		inverseDisplay = append(inverseDisplay, evaluate(0x4f6454+delta, 0xad711c+delta, raw))
	}
	object, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("VirtualAlloc").Call(0, 0x3000, 0x3000, 0x04)
	if object == 0 {
		panic(e)
	}
	objectBytes := unsafe.Slice((*byte)(unsafe.Pointer(object)), 0x3000)
	word(0xc30608, int(object))
	battery := map[string][]float64{}
	for _, kind := range []byte{0x38, 0x5d, 0x5e, 0x63} {
		objectBytes[0x20d5] = kind
		for raw := 0; raw < 256; raw++ {
			name := fmt.Sprintf("%02x", kind)
			battery[name] = append(battery[name], convertCallback(0x54f9d0+delta, uint32(object), uint32(raw)))
		}
	}
	type mapCase struct {
		Flags  int       `json:"flags"`
		Offset int       `json:"offset"`
		Slope  int       `json:"slope"`
		Values []float64 `json:"values"`
	}
	mapCases := []mapCase{{Flags: 8, Offset: 0, Slope: 0}, {Flags: 0, Offset: 100, Slope: 500}, {Flags: 0, Offset: 35, Slope: 826}, {Flags: 0, Offset: -100, Slope: 500}}
	for i := range mapCases {
		c := &mapCases[i]
		binary.LittleEndian.PutUint32(objectBytes[0x235c:], uint32(c.Flags))
		binary.LittleEndian.PutUint32(objectBytes[0x1e74:], uint32(c.Offset))
		binary.LittleEndian.PutUint32(objectBytes[0x1e78:], uint32(c.Slope))
		for raw := 0; raw < 256; raw++ {
			c.Values = append(c.Values, convertCallback(0x54ec88+delta, uint32(object), uint32(raw)))
		}
	}
	type featureCase struct {
		First  uint16 `json:"first_word"`
		Second uint16 `json:"second_word"`
		Value  uint32 `json:"feature27"`
	}
	var features []featureCase
	for _, first := range []uint16{0x2480, 0x24a0, 0, 0xffff} {
		for _, second := range []uint16{0, 0x89, 0x09, 0xffff} {
			binary.LittleEndian.PutUint32(objectBytes[0x235c:], uint32(first))
			binary.LittleEndian.PutUint32(objectBytes[0x2360:], uint32(second))
			features = append(features, featureCase{first, second, feature(0x4ffd10+delta, uint32(object), 27)})
		}
	}
	check(json.NewEncoder(os.Stdout).Encode(struct {
		Source         string                        `json:"exe_sha256"`
		Results        map[string]map[string][]int64 `json:"results"`
		Battery        map[string][]float64          `json:"battery"`
		MAP            []mapCase                     `json:"map"`
		Features       []featureCase                 `json:"features"`
		Inverse        []uint32                      `json:"default_inverse_quarter_degrees"`
		InverseDisplay []int64                       `json:"default_inverse_display"`
	}{hash, results, battery, mapCases, features, inverse, inverseDisplay}))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
