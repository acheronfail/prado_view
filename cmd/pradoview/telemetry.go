package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/replay"
	"github.com/acheronfail/prado_view/internal/report"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func inspectConfig(args []string, out, errout io.Writer) error {
	fs := flag.NewFlagSet("config", flag.ContinueOnError)
	fs.SetOutput(errout)
	input := fs.String("input", "", "saved AEB configuration")
	resources := fs.String("resources", "", "original Resources.dll for encrypted files")
	decoded := fs.String("decoded", "", "optional new decoded INI file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *input == "" || fs.NArg() != 0 {
		return fmt.Errorf("--input is required")
	}
	b, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	var key []byte
	if *resources != "" {
		key, err = config.FileKey(*resources)
		if err != nil {
			return err
		}
	}
	b, err = config.Decode(b, key)
	if err != nil {
		return err
	}
	f, err := config.Parse(b)
	if err != nil {
		return err
	}
	if *decoded != "" {
		file, err := os.OpenFile(*decoded, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(b)
		closeErr := file.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return json.NewEncoder(out).Encode(f)
}

func dumpProfile(ctx context.Context, c *protocol.Client, enc *json.Encoder, p telemetry.ReadPlan, interval time.Duration) error {
	for i, r := range p.Reads {
		if ctx.Err() != nil {
			return nil
		}
		var raw []byte
		var err error
		if r.Kind == "packet" {
			raw, err = c.ReadPacket(byte(r.Record))
		} else {
			raw, err = c.ReadParameter(r.Record, r.Row, r.Column, r.Vector)
		}
		if err != nil {
			return fmt.Errorf("profile read %d (%+v): %w", i+1, r, err)
		}
		if err := enc.Encode(struct {
			Time    time.Time          `json:"time"`
			Read    telemetry.ReadSpec `json:"read"`
			Payload string             `json:"payload_hex"`
		}{time.Now().UTC(), r, hex.EncodeToString(raw)}); err != nil {
			return err
		}
		if i+1 < len(p.Reads) {
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil
			case <-timer.C:
			}
		}
	}
	return nil
}

func writeCatalog(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("catalog", flag.ContinueOnError)
	filter := fs.String("filter", "", "match form, field or class")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments")
	}
	if *filter == "" {
		_, err := out.Write(telemetry.Catalog)
		return err
	}
	var catalog struct {
		Components []json.RawMessage `json:"components"`
	}
	if err := json.Unmarshal(telemetry.Catalog, &catalog); err != nil {
		return err
	}
	rows := []json.RawMessage{}
	for _, row := range catalog.Components {
		if strings.Contains(strings.ToLower(string(row)), strings.ToLower(*filter)) {
			rows = append(rows, row)
		}
	}
	return json.NewEncoder(out).Encode(rows)
}

func decodePacket(args []string, out, errout io.Writer) error {
	fs := flag.NewFlagSet("decode-packet", flag.ContinueOnError)
	fs.SetOutput(errout)
	id := fs.Uint("record", 0, "packet ID")
	tb := fs.Uint("timebase", 0, "verified timing timebase")
	text := fs.String("hex", "", "raw payload hex (without ACK/length/checksum)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *tb == 0 || *tb > 65535 {
		return fmt.Errorf("--timebase 1..65535 is required")
	}
	b, err := hex.DecodeString(strings.Join(strings.Fields(*text), ""))
	if err != nil {
		return err
	}
	switch *id {
	case 1:
		m, err := telemetry.DecodeMain(b, uint16(*tb))
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(m)
	case 4, 5:
		c, err := telemetry.DecodeCylinders(b, uint16(*tb))
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(c)
	default:
		return fmt.Errorf("supported packets: 1 (main), 4 (petrol), 5 (gas)")
	}
}

func readCalibrationContext(c *protocol.Client, context *telemetry.Context) error {
	read := func(id uint16, vector bool) ([]byte, error) {
		b, err := c.ReadParameter(id, -1, -1, vector)
		if err != nil {
			return nil, fmt.Errorf("calibration record %d: %w", id, err)
		}
		context.Parameters = append(context.Parameters, telemetry.Parameter{Record: id, Vector: vector, Time: time.Now().UTC(), Hex: hex.EncodeToString(b)})
		return b, nil
	}
	flags, err := read(3, true)
	if err != nil {
		return err
	}
	if len(flags) != 4 {
		return fmt.Errorf("calibration record 3 requires two words")
	}
	for _, id := range []uint16{120, 134, 194} {
		if _, err := read(id, id != 134); err != nil {
			return err
		}
	}
	if binary.LittleEndian.Uint16(flags[2:])&4 != 0 {
		for _, id := range []uint16{138, 139} {
			if _, err := read(id, true); err != nil {
				return err
			}
		}
	}
	return nil
}

func monitor(ctx context.Context, c *protocol.Client, encoder *json.Encoder, count int, interval time.Duration, timebase uint16, calibration *telemetry.Context) error {
	source := "explicit override"
	if timebase == 0 {
		raw, err := c.ReadParameter(121, -1, -1, false)
		if err != nil {
			return fmt.Errorf("read ECU timebase (record 121): %w", err)
		}
		words, err := protocol.Words(raw)
		if err != nil || len(words) != 1 || words[0] == 0 {
			return fmt.Errorf("invalid ECU timebase payload %x", raw)
		}
		timebase = words[0]
		source = "ECU scalar record 121"
	}
	for i := 0; count == 0 || i < count; i++ {
		if ctx.Err() != nil {
			return nil
		}
		packets := []telemetry.Packet{}
		for _, id := range []byte{1, 4, 5} {
			raw, err := c.ReadPacket(id)
			if err != nil {
				return fmt.Errorf("read packet %d: %w", id, err)
			}
			packets = append(packets, telemetry.Packet{Record: id, Time: time.Now().UTC(), Hex: hex.EncodeToString(raw)})
		}
		sample, err := telemetry.DecodePackets(packets, timebase, source)
		if err != nil {
			return err
		}
		if calibration != nil {
			if err := calibration.Apply(&sample.Main); err != nil {
				return err
			}
			sample.Context = calibration
		}
		if err := encoder.Encode(sample); err != nil {
			return err
		}
		if count != 0 && i+1 == count {
			break
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
	return nil
}

func buildReport(args []string, out, errout io.Writer) (result error) {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(errout)
	input := fs.String("input", "", "monitor JSONL capture")
	output := fs.String("output", "", "new self-contained HTML report")
	configPath := fs.String("config", "", "optional decoded INI calibration belonging to this capture")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *input == "" || *output == "" {
		return fmt.Errorf("--input and --output are required")
	}
	var calibration *config.File
	if *configPath != "" {
		b, err := os.ReadFile(*configPath)
		if err != nil {
			return err
		}
		f, err := config.Parse(b)
		if err != nil {
			return err
		}
		calibration = &f
	}
	f, err := os.Open(*input)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 65536), 1024*1024)
	samples := []telemetry.Snapshot{}
	for scanner.Scan() {
		a, e := telemetry.RecordingAction(scanner.Bytes())
		if e != nil {
			return e
		}
		if a != nil {
			continue
		}
		var s telemetry.Snapshot
		if err := json.Unmarshal(scanner.Bytes(), &s); err != nil {
			return fmt.Errorf("line %d: %w", len(samples)+1, err)
		}
		if s.EngineOnly {
			continue
		}
		// Recompute decoded fields from the raw packet evidence. This prevents a
		// modified/older capture's cached numbers from silently driving the report.
		decoded, err := telemetry.DecodePackets(s.Packets, s.Timebase, s.TimebaseSource)
		if err != nil {
			return fmt.Errorf("line %d: %w", len(samples)+1, err)
		}
		if s.Context != nil {
			if err := s.Context.Apply(&decoded.Main); err != nil {
				return err
			}
			decoded.Context = s.Context
		}
		decoded.Simulated = s.Simulated || strings.Contains(s.TimebaseSource, "SIMULATED")
		if s.Diagnosis != nil {
			decoded.Diagnosis, err = telemetry.DecodeDiagnosis(s.Diagnosis.Parameters)
			if err != nil {
				return fmt.Errorf("line %d: %w", len(samples)+1, err)
			}
		}
		if calibration != nil {
			if err := telemetry.ApplyConfig(&decoded.Main, *calibration); err != nil {
				return err
			}
		}
		samples = append(samples, decoded)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	fOut, err := os.OpenFile(*output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() {
		err := fOut.Close()
		if result == nil {
			result = err
		}
		if result != nil {
			os.Remove(*output)
		}
	}()
	if err := report.Write(fOut, samples); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Wrote %s (%d samples)\n", *output, len(samples))
	return err
}

func readField(c *protocol.Client, encoder *json.Encoder, name string) error {
	f, err := telemetry.FindField(name)
	if err != nil {
		return err
	}
	p := f.Properties
	emit := func(raw []byte) error {
		v, err := telemetry.DecodeField(f, raw)
		if err != nil {
			return err
		}
		return encoder.Encode(v)
	}
	if f.Class == "TAebPacketData" {
		raw, err := c.ReadPacket(byte(p.Code))
		if err != nil {
			return err
		}
		return emit(raw)
	}
	if f.Class == "TAebMatrix" && p.Type == "mtMatrix" {
		if p.Rows < 1 {
			return fmt.Errorf("matrix has no known row count")
		}
		for row := 0; row < p.Rows; row++ {
			raw, err := c.ReadParameter(p.Code, row, -1, true)
			if err != nil {
				return err
			}
			v, err := telemetry.DecodeField(f, raw)
			if err != nil {
				return err
			}
			if err := encoder.Encode(struct {
				Row int `json:"row"`
				telemetry.FieldValue
			}{row, v}); err != nil {
				return err
			}
		}
		return nil
	}
	row, column := -1, -1
	if p.Type == "ntVectorElement" {
		row = p.Row
	}
	if p.Type == "ntMatrixElement" {
		row, column = p.Row, p.Column
	}
	vector := f.Class == "TAebVector" || f.Class == "TAebMatrix"
	raw, err := c.ReadParameter(p.Code, row, column, vector)
	if err != nil {
		return err
	}
	return emit(raw)
}

func importCapture(args []string, out, errout io.Writer) (result error) {
	fs := flag.NewFlagSet("import-capture", flag.ContinueOnError)
	fs.SetOutput(errout)
	input := fs.String("input", "", "native Wine serial JSONL log")
	output := fs.String("output", "", "new monitor-compatible JSONL capture")
	transactions := fs.String("transactions", "", "optional new JSONL transaction log")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *input == "" || *output == "" {
		return fmt.Errorf("--input and --output are required")
	}
	f, err := os.Open(*input)
	if err != nil {
		return err
	}
	defer f.Close()
	r, err := replay.Import(f)
	if err != nil {
		return err
	}
	if len(r.Snapshots) == 0 {
		return fmt.Errorf("no complete packet 1/4/5 groups with observed timebase; %d validated transactions, %d rejected", len(r.Transactions), r.Rejected)
	}
	write := func(path string, values any) error {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(f)
		switch v := values.(type) {
		case []telemetry.Snapshot:
			for _, x := range v {
				if err = enc.Encode(x); err != nil {
					break
				}
			}
		case []replay.Transaction:
			for _, x := range v {
				if err = enc.Encode(x); err != nil {
					break
				}
			}
		}
		closeErr := f.Close()
		if err != nil {
			return err
		}
		return closeErr
	}
	if err := write(*output, r.Snapshots); err != nil {
		return err
	}
	if *transactions != "" {
		if err := write(*transactions, r.Transactions); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(out, "Imported %d validated transactions (%d rejected); wrote %d packet groups to %s\n", len(r.Transactions), r.Rejected, len(r.Snapshots), *output)
	return err
}
