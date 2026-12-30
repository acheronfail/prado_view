package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestReportRecomputesSensorContextFromEvidence(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "capture.jsonl")
	output := filepath.Join(dir, "report.html")
	b := make([]byte, 30)
	b[19] = 204
	stale := 98765432.0
	s := telemetry.Snapshot{Timebase: 2560, Main: telemetry.Main{BatteryV: &stale}, Packets: []telemetry.Packet{
		{Record: 1, Time: time.Unix(100, 0), Hex: fmt.Sprintf("%x", b)},
		{Record: 4, Time: time.Unix(100, 1), Hex: "000000000000ffff000000000000ffff"},
		{Record: 5, Time: time.Unix(100, 2), Hex: "000000000000ffff000000000000ffff"},
	}, Context: &telemetry.Context{Identification: "0038340b", Parameters: []telemetry.Parameter{{Record: 194, Vector: true, Hex: strings.Repeat("00", 30)}}}}
	encoded, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	var out, errout bytes.Buffer
	if err := run(context.Background(), []string{"report", "--input", input, "--output", output}, &out, &errout); err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html, []byte(`"battery_v":12`)) || bytes.Contains(html, []byte("98765432")) {
		t.Fatal("report trusted stale derived values")
	}
}

type dumpPeer struct {
	requests bytes.Buffer
	response bytes.Buffer
}

func (p *dumpPeer) Write(b []byte) (int, error) {
	p.requests.Write(b)
	p.response.Write([]byte{0x53, 0, 0x53})
	return len(b), nil
}
func (p *dumpPeer) Read(b []byte) (int, error) { return p.response.Read(b) }

func TestDumpReproducesCapturedReadRequests(t *testing.T) {
	plan, err := telemetry.PradoPlan()
	if err != nil {
		t.Fatal(err)
	}
	peer := &dumpPeer{}
	var out bytes.Buffer
	c := &protocol.Client{Transport: peer, Echo: protocol.EchoNone, Version: 0}
	if err := dumpProfile(context.Background(), c, json.NewEncoder(&out), plan, 0); err != nil {
		t.Fatal(err)
	}
	// Hash of all 251 distinct successful read requests, in first-observed
	// order, from the real Wine session. Excludes session/write operations.
	if got := fmt.Sprintf("%x", sha256.Sum256(peer.requests.Bytes())); got != "2f3cd6bd0d5d7097c8975f2358339d79ac44b7c39d8c34666986cc0f68d38841" {
		t.Fatalf("request stream changed: %s", got)
	}
	if bytes.Count(out.Bytes(), []byte{'\n'}) != 251 {
		t.Fatal("missing read results")
	}
}

func TestDecodeCLI(t *testing.T) {
	var out, errout bytes.Buffer
	if err := run(context.Background(), []string{"decode", "--hex", "53 04 01 02 03 04 61"}, &out, &errout); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"payload_hex":"01020304"`) || !strings.Contains(out.String(), `"uint16_le":[513,1027]`) {
		t.Fatal(out.String())
	}
}

func TestInvalidLiveArgumentsBeforeOpeningDevice(t *testing.T) {
	for _, args := range [][]string{
		{"read-record", "--device", "/does/not/exist"},
		{"read-record", "--device", "/does/not/exist", "--record", "256"},
		{"identify", "--device", "/does/not/exist", "--echo", "invalid"},
	} {
		var out, errout bytes.Buffer
		err := run(context.Background(), args, &out, &errout)
		if err == nil || strings.Contains(err.Error(), "open serial") {
			t.Fatalf("args %v: %v", args, err)
		}
	}
}
