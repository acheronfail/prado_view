package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
	"github.com/acheronfail/prado_view/internal/obdble"
	"github.com/acheronfail/prado_view/internal/serial"
)

func runOBDTrims(ctx context.Context, args []string, out, errout io.Writer) error {
	fs := flag.NewFlagSet("obd-trims", flag.ContinueOnError)
	fs.SetOutput(errout)
	device := fs.String("device", "", "ELM327 serial device")
	ble := fs.String("ble", "", "OBD-AUS BLE name, macOS peripheral UUID or Windows Bluetooth address")
	baud := fs.Int("baud", 38400, "computer-to-adapter baud rate")
	compressor := fs.Bool("compressor", true, "record Toyota A/C compressor clutch status")
	probe := fs.Bool("probe-ac", false, "capture undecoded read-only Toyota compressor candidate replies as JSONL")
	diagnostics := fs.Bool("diagnostics", true, "record slower long-term trims, coolant and vehicle speed")
	full := fs.Bool("full", false, "query RPM and loop status every cycle instead of prioritizing trims")
	count := fs.Int("count", 0, "samples to record (0 continues until Ctrl-C)")
	interval := fs.Duration("interval", 0, "delay between samples")
	trace := fs.String("trace", "", "create a raw adapter I/O JSONL file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || (*device == "") == (*ble == "") || *count < 0 || *interval < 0 {
		return fmt.Errorf("usage: pradoview obd-trims (--device PATH | --ble NAME) [--baud N] [--count N] [--interval DURATION] [--trace PATH]")
	}
	return withOBDPort(ctx, *device, *ble, *baud, *trace, func(transport io.ReadWriter) error {
		if *probe {
			client, err := obd.ConnectPrado(ctx, transport)
			if err != nil {
				return err
			}
			encoder := json.NewEncoder(out)
			for i := 0; *count == 0 || i < *count; i++ {
				replies, err := client.ProbeCompressor(ctx)
				if err != nil {
					return err
				}
				for _, reply := range replies {
					if err := encoder.Encode(reply); err != nil {
						return err
					}
				}
				if *count > 0 && i+1 == *count {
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
		return writeOBDTrims(ctx, transport, out, *count, *interval, *full, *diagnostics, *compressor)
	})
}

func withOBDPort(ctx context.Context, device, ble string, baud int, trace string, run func(io.ReadWriter) error) error {
	var port io.ReadWriteCloser
	var err error
	if ble != "" {
		port, err = obdble.Open(ctx, ble, 25*time.Second)
	} else {
		port, err = serial.Open(device, baud, 5*time.Second)
	}
	if err != nil {
		return err
	}
	defer port.Close()

	var transport io.ReadWriter = port
	if trace != "" {
		file, err := os.OpenFile(trace, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		defer file.Close()
		transport = &traced{ReadWriter: port, encoder: json.NewEncoder(file)}
	}
	return run(transport)
}

func writeOBDTrims(ctx context.Context, transport io.ReadWriter, out io.Writer, count int, interval time.Duration, full bool, diagnostics bool, compressor bool) error {
	client, err := obd.ConnectPrado(ctx, transport)
	if err != nil {
		return err
	}
	client.SetDiagnostics(diagnostics)
	client.SetCompressor(compressor)
	writer := csv.NewWriter(out)
	write := func(row []string) error {
		if err := writer.Write(row); err != nil {
			return err
		}
		writer.Flush()
		return writer.Error()
	}
	if err := write([]string{"time_utc", "rpm", "stft_bank1_pct", "stft_bank2_pct", "fuel_system1_status_hex", "fuel_system2_status_hex", "aux_time_utc", "ltft_bank1_pct", "ltft_bank1_time", "ltft_bank2_pct", "ltft_bank2_time", "coolant_c", "coolant_time", "ac_compressor_on", "ac_compressor_time", "vehicle_speed_kmh", "vehicle_speed_time"}); err != nil {
		return err
	}
	for i := 0; count == 0 || i < count; i++ {
		var sample obd.Sample
		if full {
			sample, err = client.Next(ctx)
		} else {
			sample, err = client.NextTrims(ctx)
		}
		if errors.Is(err, context.Canceled) {
			return nil
		}
		if err != nil {
			return err
		}
		row := []string{
			sample.Time.Format(time.RFC3339Nano), obdNumber(sample.RPM),
			obdNumber(sample.STFT1), obdNumber(sample.STFT2),
			obdStatus(sample.Status[0]), obdStatus(sample.Status[1]), sample.AuxTime.Format(time.RFC3339Nano),
		}
		appendReading := func(reading *obd.Reading) {
			if reading == nil {
				row = append(row, "", "")
			} else {
				row = append(row, obdNumber(&reading.Value), reading.Time.Format(time.RFC3339Nano))
			}
		}
		appendReading(sample.LTFT1)
		appendReading(sample.LTFT2)
		appendReading(sample.Coolant)
		if sample.ACCompressor == nil {
			row = append(row, "", "")
		} else {
			row = append(row, strconv.FormatBool(sample.ACCompressor.On), sample.ACCompressor.Time.Format(time.RFC3339Nano))
		}
		appendReading(sample.VehicleSpeed)
		if err := write(row); err != nil {
			return err
		}
		if count > 0 && i+1 == count {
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

func obdNumber(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}

func obdStatus(value byte) string {
	if value == 0 {
		return ""
	}
	return fmt.Sprintf("%02X", value)
}
