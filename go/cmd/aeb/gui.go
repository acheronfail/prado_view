package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"aeb.local/client/internal/desktop"
	"aeb.local/client/internal/gui"
	"aeb.local/client/internal/serial"
)

func runGUI(ctx context.Context, args []string, out, errout io.Writer) error {
	fs := flag.NewFlagSet("gui", flag.ContinueOnError)
	fs.SetOutput(errout)
	fs.Usage = func() {
		fmt.Fprintln(errout, "Usage: aeb gui [options] [RECORDING]")
		fs.PrintDefaults()
	}
	noOpen := fs.Bool("no-open", false, "serve the UI without opening a window")
	browser := fs.Bool("browser", false, "open the system browser instead of a native window")
	data := fs.String("data-dir", "", "session storage (default: user application data)")
	device := fs.String("device", "", "additional explicit serial device if OS discovery omits it")
	demoHistory := fs.Duration("demo-history", 0, "seed up to 30m of simulated data for offline chart stress testing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("usage: aeb gui [options] [RECORDING]")
	}
	exports := ""
	if *data == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		*data = filepath.Join(base, "GasScope")
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		exports = filepath.Join(home, "Downloads")
	}
	if *demoHistory < 0 || *demoHistory > 30*time.Minute {
		return fmt.Errorf("--demo-history must be between 0 and 30m")
	}
	options := gui.Options{DataDir: *data, ExportDir: exports, DemoHistory: *demoHistory}
	if *device != "" {
		options.Ports = func() ([]string, error) {
			ports, err := serial.Ports()
			for _, p := range ports {
				if p == *device {
					return ports, err
				}
			}
			return append(ports, *device), err
		}
	}
	server, err := gui.Listen(options)
	if err != nil {
		return err
	}
	defer server.Close()
	if fs.NArg() == 1 {
		if err := server.OpenRecording(ctx, fs.Arg(0)); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, "GasScope:", server.URL)
	fmt.Fprintln(out, "Recordings:", filepath.Join(*data, "sessions"))
	if !*noOpen {
		if desktop.Available && !*browser {
			return desktop.Open(ctx, server.URL, func(ctx context.Context, path string) {
				if err := server.OpenRecording(ctx, path); err != nil && ctx.Err() == nil {
					fmt.Fprintln(errout, err)
				}
			})
		}
		if err := desktop.Browser(server.URL); err != nil {
			return err
		}
	}
	<-ctx.Done()
	return nil
}
