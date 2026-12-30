package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/acheronfail/prado_view/internal/obd"
)

func runOBDSRS(ctx context.Context, args []string, out, errout io.Writer) error {
	fs := flag.NewFlagSet("obd-srs", flag.ContinueOnError)
	fs.SetOutput(errout)
	device := fs.String("device", "", "ELM327 serial device")
	ble := fs.String("ble", "", "OBD-AUS BLE name or identifier")
	baud := fs.Int("baud", 38400, "computer-to-adapter baud rate")
	trace := fs.String("trace", "", "create a new raw adapter I/O JSONL file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || (*device == "") == (*ble == "") {
		return fmt.Errorf("usage: pradoview obd-srs (--device PATH | --ble OBD-AUS) [--baud N] [--trace PATH]")
	}
	return withOBDPort(ctx, *device, *ble, *baud, *trace, func(transport io.ReadWriter) error {
		result, err := obd.ReadPradoSRS(ctx, transport)
		if encErr := json.NewEncoder(out).Encode(result); encErr != nil {
			return encErr
		}
		return err
	})
}
