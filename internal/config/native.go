package config

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
)

//go:embed native_model2568d.json
var nativeSchemaJSON []byte

type nativeSource struct {
	Query
	Element int  `json:"element"`
	Width   int  `json:"width"`
	Signed  bool `json:"signed"`
	Count   int  `json:"count"`
}

type nativeField struct {
	Section string         `json:"section"`
	Key     string         `json:"key"`
	Default string         `json:"default"`
	Boolean bool           `json:"boolean"`
	Sources []nativeSource `json:"sources"`
}

type nativeSchema struct {
	Identification string        `json:"identification"`
	Timebase       uint16        `json:"timebase"`
	Fields         []nativeField `json:"fields"`
}

// The embedded schema and its nested slices are shared read-only across readers.
var loadNativeSchema = sync.OnceValues(func() (*nativeSchema, error) {
	var schema nativeSchema
	if err := json.Unmarshal(nativeSchemaJSON, &schema); err != nil {
		return nil, err
	}
	return &schema, nil
})

// ReadNativeFields assembles the native serializer's fields from fresh queries
// and separately recovered factory defaults. This is an intermediate document:
// component fields and application metadata must be assembled before encoding a
// complete AEB file. The acquisition owner must exclusively own reader's source.
func ReadNativeFields(ctx context.Context, reader *Reader, identification string) (Document, error) {
	schema, err := loadNativeSchema()
	if err != nil {
		return nil, err
	}
	if identification != schema.Identification {
		return nil, fmt.Errorf("unsupported ECU configuration profile %s", identification)
	}
	if reader.version != 0 {
		return nil, fmt.Errorf("unsupported configuration protocol version %d", reader.version)
	}
	scale, err := reader.Read(ctx, Query{121, -1, -1, false})
	if err != nil {
		return nil, err
	}
	if !scale.Available || len(scale.Data) != 2 || binary.LittleEndian.Uint16(scale.Data) != schema.Timebase {
		return nil, fmt.Errorf("unsupported configuration timing scale")
	}
	flags, err := reader.Read(ctx, Query{3, -1, -1, true})
	if err != nil {
		return nil, err
	}

	if !flags.Available || len(flags.Data) != 4 {
		return nil, fmt.Errorf("unsupported configuration capability profile")
	}
	f1, f2 := binary.LittleEndian.Uint16(flags.Data), binary.LittleEndian.Uint16(flags.Data[2:])
	extendedStrategy := !ordinaryFlag1(uint64(f1)) || !ordinaryFlag2(uint64(f2))
	if extendedStrategy {
		if !strategyReadFlags(f1, f2) {
			return nil, fmt.Errorf("unsupported configuration capability profile")
		}
		extra, e := reader.Read(ctx, Query{192, -1, -1, true})
		if e != nil {
			return nil, e
		}
		if !extra.Available || len(extra.Data) != 4 || binary.LittleEndian.Uint16(extra.Data) != 0 || binary.LittleEndian.Uint16(extra.Data[2:])&^uint16(64) != 0 || (f2&16384 != 0 && extra.Data[2]&64 != 0) {
			return nil, fmt.Errorf("unsupported injection strategy read profile")
		}
		// Version0 was checked above: extended371 cannot be queried and
		// the component reader therefore uses the audited module0 schema.
	}

	sensor, err := reader.Read(ctx, Query{134, -1, -1, false})
	if err != nil {
		return nil, err
	}
	if !sensor.Available {
		return nil, fmt.Errorf("unsupported configuration temperature profile")
	}
	if _, err := ordinarySensorSelector(sensor.Data); err != nil {
		return nil, fmt.Errorf("unsupported configuration temperature profile: %w", err)
	}
	if extendedStrategy {
		selector, _ := ordinarySensorSelector(sensor.Data)
		if selector != 0 {
			return nil, fmt.Errorf("unsupported strategy temperature profile")
		}
	}
	// Native550eec/5108c5 reads30 capability bytes separately from saved fields.
	// Keep unavailable capability evidence; do not serialize fabricated support.
	capabilities, e := reader.Read(ctx, Query{194, -1, -1, true})
	if e != nil {
		return nil, e
	}
	if capabilities.Available && len(capabilities.Data) != 30 {
		return nil, fmt.Errorf("invalid ECU feature capability length")
	}
	// Native514afb reads the legacy feature version separately from saved
	// configuration fields. Keep its fresh availability; never save a default.
	features, e := reader.Read(ctx, Query{21, -1, -1, false})
	if e != nil {
		return nil, e
	}
	if features.Available && len(features.Data) != 1 {
		return nil, fmt.Errorf("invalid ECU feature version length")
	}
	metadata, err := readNativeMetadata(ctx, reader)
	if err != nil {
		return nil, err
	}
	var doc Document
	sections := map[string]int{}
	for _, field := range schema.Fields {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		value := field.Default
		// Later successful reads win, matching the native assignments when a field
		// has both a broad vector and a more specific element source. An unsupported
		// later query preserves the previous successful assignment, not zero.
		for _, source := range field.Sources {
			result, err := reader.Read(ctx, source.Query)
			if err != nil {
				return nil, err
			}
			if !result.Available {
				continue
			}
			raw, err := nativeInteger(source, result.Data)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", field.Section, field.Key, err)
			}
			if field.Boolean {
				raw = int64(uint8(raw))
				if raw != 0 {
					raw = 1
				}
			}
			value = strconv.FormatInt(raw, 10)
		}
		if updated, ok := metadata[field.Section+"."+field.Key]; ok {
			value = updated
		}
		index, ok := sections[field.Section]
		if !ok {
			index = len(doc)
			sections[field.Section] = index
			doc = append(doc, Section{Name: field.Section})
		}
		doc[index].Entries = append(doc[index].Entries, Entry{field.Key, value})
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return doc, nil
}

// Native 510b18..510d7d expands record27's 48 packed bytes into 64 printable
// characters. Each group starts with the three input bytes' high two bits,
// followed by each low six-bit value, then adds ASCII space to all characters.
// Record53 contains the official flag and a NUL-terminated 28-byte description;
// native 505134 and 51cc8f copy the same data into the file metadata.
func readNativeMetadata(ctx context.Context, reader *Reader) (map[string]string, error) {
	values := map[string]string{}
	description, err := reader.Read(ctx, Query{53, -1, -1, true})
	if err != nil {
		return nil, err
	}
	if description.Available {
		if len(description.Data) != 30 {
			return nil, fmt.Errorf("invalid configuration description length")
		}
		text := description.Data[2:]
		if end := bytes.IndexByte(text, 0); end >= 0 {
			text = text[:end]
		}
		values["Generale.DescrizAuto"] = string(text)
		values["Generale.Ufficiale"] = "0"
		if description.Data[0]&0x80 != 0 {
			values["Generale.Ufficiale"] = "1"
		}
	}
	var packed [48]byte
	for index := range packed {
		result, err := reader.Read(ctx, Query{27, index, -1, false})
		if err != nil {
			return nil, err
		}
		if !result.Available {
			for skipped := index + 1; skipped < len(packed); skipped++ {
				reader.skipProgress(Query{27, skipped, -1, false})
			}
			break
		}
		if len(result.Data) != 1 {
			return nil, fmt.Errorf("invalid configuration note element length")
		}
		packed[index] = result.Data[0]
	}
	notes := make([]byte, 64)
	for index := 0; index < 16; index++ {
		a, b, c := packed[index*3], packed[index*3+1], packed[index*3+2]
		notes[index*4] = (a>>6 | (b>>6)<<2 | (c>>6)<<4) + 0x20
		notes[index*4+1], notes[index*4+2], notes[index*4+3] = (a&63)+0x20, (b&63)+0x20, (c&63)+0x20
	}
	values["Generale.NoteConfig"] = string(notes)
	return values, nil
}

func nativeInteger(source nativeSource, data []byte) (int64, error) {
	width := source.Width
	// This exact scalar's native descriptor says word but its captured reply is
	// one byte. Do not generalize that exception to unrelated records/vectors.
	if source.Record == 134 && source.Row < 0 && !source.Vector && len(data) == 1 && width == 2 {
		width = 1
	}
	count := source.Count
	if count == 0 {
		count = 1
	}
	if (width != 1 && width != 2) || source.Element < 0 || len(data) != count*width || source.Element >= len(data)/width {
		return 0, fmt.Errorf("invalid parameter payload length %d", len(data))
	}
	offset := source.Element * width
	if width == 1 {
		if source.Signed {
			return int64(int8(data[offset])), nil
		}
		return int64(data[offset]), nil
	}
	raw := binary.LittleEndian.Uint16(data[offset:])
	if source.Signed {
		return int64(int16(raw)), nil
	}
	return int64(raw), nil
}
