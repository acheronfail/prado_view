package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/acheronfail/prado_view/internal/desktop"
	"github.com/acheronfail/prado_view/internal/inspect"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/serial"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"github.com/acheronfail/prado_view/internal/updater"
)

const usage = `pradoview — experimental AEB2001N protocol research client

  pradoview gui [RECORDING]                   Open Prado View, optionally in replay mode
  pradoview gui --browser                     Open in the system browser
  pradoview gui --no-open                      Serve without opening a window

  pradoview inspect PATH                      Inspect a Windows EXE/DLL offline
  pradoview ports                             List serial port candidates
  pradoview obd-srs --ble OBD-AUS             Experimental read-only Toyota SRS snapshot (or --device PATH)
  pradoview obd-trims --device PATH           Log early Prado engine fuel trims as CSV
  pradoview obd-trims --ble OBD-AUS             Connect via BLE on macOS
  pradoview decode --hex HEX                  Validate an ACK/count/payload/checksum response
  pradoview identify --device PATH [options]   Request raw ECU identification
  pradoview read-record --device PATH --record ID [options]

  pradoview read-field --device PATH --name Form.Name
  pradoview native-catalog                    List native parameter-read call sites
  pradoview read-profile                      Show the 251 reads captured on MODELLO_2568D
  pradoview dump --device PATH [options]       Repeat that profile on matching ECU/firmware
  pradoview catalog [--filter TEXT]            List extracted app field metadata
  pradoview read-packet --device PATH --record ID [options]
  pradoview read-parameter --device PATH --record CODE [--row N] [--column N] [--vector]
  pradoview monitor --device PATH [--timebase N] [--count N] [--interval 200ms]
              [--read-calibration]       Read this ECU's sensor calibration too
  pradoview decode-packet --record ID --timebase N --hex HEX
  pradoview import-capture --input SERIAL.jsonl --output CAPTURE.jsonl
  pradoview config --input CONFIG.ml8 [--resources Resources.dll] [--decoded OUTPUT.ini]
  pradoview report --input CAPTURE.jsonl --output REPORT.html

Monitor reads packets 1 (main), 4 (petrol), 5 (gas); timebase defaults to
reading parameter 121. Internal channel IDs A-I,L map to two app display groups A-E.

Live options:
  --baud 9600          Serial speed (8N1); confirm against the working AEB session
  --echo byte          byte, frame or none; serial adapters normally echo requests
  --timeout 1s         Maximum wait for each serial read/write (1ms–1m)
  --trace PATH         Create a new JSONL file containing timestamped raw I/O
Record options:
  --record ID          Explicit record ID, decimal or 0x-prefixed hexadecimal
  --count 1            Samples to read; 0 continues until Ctrl-C
  --interval 200ms     Delay between samples

Output is JSON/JSONL. Record payloads have no assigned cylinder labels or units.
Quit the Windows AEB app before opening the serial device.
`

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	args := os.Args[1:]
	if len(args) == 1 && desktop.Available {
		switch args[0] {
		case updater.ApplyFlag:
			if err := updater.Apply(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case updater.RestartFlag, updater.FailedFlag:
			// Keep stdout available for platforms that acknowledge startup by pipe.
			if err := runGUI(ctx, nil, io.Discard, os.Stderr); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	if len(args) == 0 && desktop.Available {
		args = []string{"gui"}
	}
	if err := run(ctx, args, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pradoview:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, errout io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}
	switch args[0] {
	case "gui":
		return runGUI(ctx, args[1:], out, errout)
	case "obd-srs":
		return runOBDSRS(ctx, args[1:], out, errout)
	case "obd-trims":
		return runOBDTrims(ctx, args[1:], out, errout)
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	case "inspect":
		if len(args) != 2 {
			return fmt.Errorf("usage: pradoview inspect PATH")
		}
		r, err := inspect.File(args[1])
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(r)
	case "ports":
		if len(args) != 1 {
			return fmt.Errorf("usage: pradoview ports")
		}
		ports, err := serial.Ports()
		if err != nil {
			return err
		}
		if ports == nil {
			ports = []string{}
		}
		return json.NewEncoder(out).Encode(ports)
	case "decode":
		fs := flag.NewFlagSet("decode", flag.ContinueOnError)
		fs.SetOutput(errout)
		hexText := fs.String("hex", "", "complete response bytes in hexadecimal")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 0 || *hexText == "" {
			return fmt.Errorf("usage: pradoview decode --hex HEX")
		}
		raw, err := hex.DecodeString(strings.Join(strings.Fields(*hexText), ""))
		if err != nil {
			return err
		}
		payload, err := protocol.DecodeResponse(raw)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(sample(payload))
	case "native-catalog":
		_, err := out.Write(telemetry.NativeReads)
		return err
	case "read-profile":
		if len(args) != 1 {
			return fmt.Errorf("usage: pradoview read-profile")
		}
		_, err := out.Write(telemetry.PradoReads)
		return err
	case "catalog":
		return writeCatalog(args[1:], out)
	case "decode-packet":
		return decodePacket(args[1:], out, errout)
	case "import-capture":
		return importCapture(args[1:], out, errout)
	case "config":
		return inspectConfig(args[1:], out, errout)
	case "report":
		return buildReport(args[1:], out, errout)
	case "identify", "read-record", "read-packet", "read-parameter", "read-field", "monitor", "dump":
		return live(ctx, args, out, errout)
	default:
		if desktop.Available {
			return runGUI(ctx, args, out, errout)
		}
		return fmt.Errorf("unknown command %q; use pradoview help", args[0])
	}
}

type recordSample struct {
	Time    string   `json:"time,omitempty"`
	Record  *uint    `json:"record,omitempty"`
	Payload string   `json:"payload_hex"`
	Words   []uint16 `json:"uint16_le,omitempty"`
}

func sample(b []byte) recordSample {
	words, _ := protocol.Words(b)
	return recordSample{Payload: hex.EncodeToString(b), Words: words}
}

type traced struct {
	io.ReadWriter
	encoder *json.Encoder
}

func (t *traced) log(direction string, b []byte, n int, err error) error {
	if n == 0 {
		return err
	}
	logErr := t.encoder.Encode(struct {
		Time      string `json:"time"`
		Direction string `json:"direction"`
		Hex       string `json:"hex"`
	}{time.Now().UTC().Format(time.RFC3339Nano), direction, hex.EncodeToString(b[:n])})
	if err != nil {
		return err
	}
	return logErr
}
func (t *traced) Read(b []byte) (int, error) {
	n, err := t.ReadWriter.Read(b)
	return n, t.log("rx", b, n, err)
}
func (t *traced) Write(b []byte) (int, error) {
	n, err := t.ReadWriter.Write(b)
	return n, t.log("tx", b, n, err)
}

func live(ctx context.Context, args []string, out, errout io.Writer) (result error) {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(errout)
	fieldName := fs.String("name", "", "catalog field Form.Name")
	device := fs.String("device", "", "serial device")
	baud := fs.Int("baud", 9600, "baud rate")
	echo := fs.String("echo", "byte", "byte, frame or none")
	timeout := fs.Duration("timeout", time.Second, "per-I/O timeout")
	trace := fs.String("trace", "", "new raw I/O JSONL file")
	id := fs.Uint("record", 0, "record ID or parameter serial code")
	row := fs.Int("row", -1, "zero-based row/element, -1 for whole value")
	column := fs.Int("column", -1, "zero-based matrix column")
	vector := fs.Bool("vector", false, "read array or matrix row")
	timebase := fs.Uint("timebase", 0, "timing timebase, 0 reads ECU parameter 121")
	readCalibration := fs.Bool("read-calibration", false, "read sensor calibration (captured MODELLO_2568D firmware 11.52 profile)")
	count := fs.Int("count", 1, "sample count, 0 for continuous")
	interval := fs.Duration("interval", 200*time.Millisecond, "delay between samples")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || *device == "" {
		return fmt.Errorf("--device PATH is required, with no positional arguments")
	}
	if *readCalibration && args[0] != "monitor" {
		return fmt.Errorf("--read-calibration is a monitor option")
	}
	if *echo != "byte" && *echo != "frame" && *echo != "none" {
		return fmt.Errorf("--echo must be byte, frame or none")
	}
	if args[0] == "read-field" && *fieldName == "" {
		return fmt.Errorf("--name Form.Name is required; use catalog to find fields")
	}
	if *count < 0 || *interval < 0 || *id > 65535 || (*id > 255 && args[0] != "read-parameter") || *timebase > 65535 {
		return fmt.Errorf("invalid count, interval or record ID")
	}
	hasRecord := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "record" {
			hasRecord = true
		}
	})
	if (args[0] == "read-record" || args[0] == "read-packet" || args[0] == "read-parameter") && !hasRecord {
		return fmt.Errorf("--record ID is required; use catalog for known fields")
	}
	var traceFile *os.File
	if *trace != "" {
		var err error
		traceFile, err = os.OpenFile(*trace, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		defer func() {
			if err := traceFile.Close(); result == nil {
				result = err
			}
		}()
	}
	port, err := serial.Open(*device, *baud, *timeout)
	if err != nil {
		return err
	}
	defer func() {
		if err := port.Close(); result == nil {
			result = err
		}
	}()
	var transport io.ReadWriter = port
	if traceFile != nil {
		transport = &traced{ReadWriter: port, encoder: json.NewEncoder(traceFile)}
	}
	client := protocol.Client{Transport: transport, Echo: protocol.Echo(*echo)}
	encoder := json.NewEncoder(out)
	if args[0] == "identify" {
		payload, err := client.Identify()
		if err != nil {
			return err
		}
		return encoder.Encode(sample(payload))
	}
	var plan telemetry.ReadPlan
	var calibration *telemetry.Context
	if *readCalibration {
		id, err := client.Identify()
		if err != nil {
			return err
		}
		if hex.EncodeToString(id) != "0038340b" {
			return fmt.Errorf("calibration read profile requires identification 0038340b; got %x", id)
		}
		calibration = &telemetry.Context{Identification: hex.EncodeToString(id), Source: "ECU calibration reads at monitor start"}
	}
	if args[0] == "dump" {
		plan, err = telemetry.PradoPlan()
		if err != nil {
			return err
		}
		identification, err := client.Identify()
		if err != nil {
			return err
		}
		if hex.EncodeToString(identification) != plan.Identification {
			return fmt.Errorf("read profile requires identification %s; got %x", plan.Identification, identification)
		}
	}
	if _, err := client.Connect(); err != nil {
		return err
	}
	if args[0] == "dump" {
		if client.Version != plan.Version {
			return fmt.Errorf("read profile requires protocol version %d", plan.Version)
		}
		return dumpProfile(ctx, &client, encoder, plan, *interval)
	}
	if args[0] == "read-field" {
		return readField(&client, encoder, *fieldName)
	}
	if args[0] == "monitor" {
		if calibration != nil {
			if err := readCalibrationContext(&client, calibration); err != nil {
				return err
			}
		}
		return monitor(ctx, &client, encoder, *count, *interval, uint16(*timebase), calibration)
	}
	for i := 0; *count == 0 || i < *count; i++ {
		if ctx.Err() != nil {
			return nil
		}
		var payload []byte
		var err error
		switch args[0] {
		case "read-packet":
			payload, err = client.ReadPacket(byte(*id))
		case "read-parameter":
			payload, err = client.ReadParameter(uint16(*id), *row, *column, *vector)
		default:
			payload, err = client.ReadRecord(byte(*id))
		}
		if err != nil {
			return err
		}
		s := sample(payload)
		s.Time = time.Now().UTC().Format(time.RFC3339Nano)
		s.Record = id
		if err := encoder.Encode(s); err != nil {
			return err
		}
		if *count != 0 && i+1 == *count {
			break
		}
		timer := time.NewTimer(*interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
	return nil
}
