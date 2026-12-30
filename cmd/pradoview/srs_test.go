package main

import (
	"io"
	"strings"
	"testing"
)

func TestSRSCLI(t *testing.T) {
	for _, args := range []string{"obd-srs", "obd-srs --ble name --device port", "obd-srs --ble name --clear", "obd-srs --ble name 14", "obd-srs --ble name --count 100"} {
		if err := run(t.Context(), strings.Fields(args), io.Discard, io.Discard); err == nil || !(strings.Contains(err.Error(), "usage:") || strings.Contains(err.Error(), "flag provided but not defined")) {
			t.Errorf("%s: %v", args, err)
		}
	}
}
