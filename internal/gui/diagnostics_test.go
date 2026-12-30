package gui

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
)

func TestOBDDiagnosticRequestValidation(t *testing.T) {
	c := testController(t)
	defer c.Close()
	mux := http.NewServeMux()
	obdRoutes(mux, c)
	for payload, want := range map[string]int{
		`{}`: 400,
		`{"device":"OBD-AUS","scope":"all","command":"14"}`: 400,
		`{"device":"OBD-AUS","scope":"watch","pids":[-1]}`:  400,
		`{"device":"OBD-AUS","scope":"body","pids":[12]}`:   400,
		`{"device":"OBD-AUS","scope":"all"} {}`:             400,
		`{"device":"OBD-AUS","scope":"all"}`:                409,
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/obd/diagnostics", strings.NewReader(payload)))
		if rec.Code != want {
			t.Fatalf("%s: got %d, want %d", payload, rec.Code, want)
		}
	}
}

// One physical connection, two targets, background polling, overlapping
// requests and cancellation while the adapter is midway through a reply.
func TestOBDDiagnosticSession(t *testing.T) {
	c := testController(t)
	defer c.Close()
	var opens, restores atomic.Int32
	var unexpected atomic.Bool
	waiting, release := make(chan struct{}), make(chan struct{})
	c.options.OpenOBD = func(ctx context.Context, name string) (io.ReadWriteCloser, error) {
		opens.Add(1)
		client, peer := net.Pipe()
		go func() {
			defer peer.Close()
			input := bufio.NewReader(peer)
			target := ""
			switches := 0
			for {
				s, err := input.ReadString('\r')
				if err != nil {
					return
				}
				cmd := strings.TrimSpace(s)
				if len(cmd) == 5 && strings.HasPrefix(cmd, "01") {
					cmd = cmd[:4]
				}
				reply := "OK"
				switch cmd {
				case "ATZ":
					reply = "ELM327 v1.5"
				case "ATE0", "ATL0", "ATH0", "ATH1", "ATM0", "ATIB96", "ATSH8213F0", "ATSH8140F0", "ATTP4", "ATAL", "ATPC":
				case "ATIIA13":
					target = "13"
					restores.Add(1)
				case "ATIIA40":
					target = "40"
				case "0100":
					reply = "410008000000"
				case "0103":
					reply = "41030202"
				case "0105":
					reply = "41057D"
				case "0107", "0109":
					reply = "41" + cmd[2:] + "80"
				case "010D":
					reply = "410D00"
				case "01E0":
					reply = "41E0911205F0"
				case "01EF":
					reply = "41EF204202"
				case "0106":
					reply = "410672"
				case "0108":
					time.Sleep(3 * time.Millisecond)
					reply = "410880"
				case "21E2":
					if target != "40" {
						unexpected.Store(true)
					}
					switches++
					if switches == 2 {
						close(waiting)
						select {
						case <-ctx.Done():
							return
						case <-release:
						}
					}
					reply = "84F04061E2008077"
				default:
					unexpected.Store(true)
					reply = "?"
				}
				if target != "13" && strings.HasPrefix(cmd, "01") {
					unexpected.Store(true)
				}
				if _, err := io.WriteString(peer, reply+"\r>"); err != nil {
					return
				}
			}
		}()
		return client, nil
	}
	const device = "OBD-AUS"
	if err := c.ConnectOBD(device); err != nil {
		t.Fatal(err)
	}
	connected := func() bool { return c.OBD().Status == "connected" && c.OBD().Inspection == nil }
	waitFor(t, connected)
	timeline := c.State().Timeline.ID
	if _, err := c.readDiagnostics(t.Context(), "other", obd.DiagnosticPlan{Scope: "sensors"}); err == nil {
		t.Fatal("accepted device mismatch")
	}
	mux := http.NewServeMux()
	obdRoutes(mux, c)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/obd/diagnostics", strings.NewReader(`{"device":"OBD-AUS","scope":"sensors","label":"Parked"}`)))
	var report obd.DiagnosticReport
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &report) != nil || report.Error != "" || report.Target != "13" || len(report.Reads) != 2 || len(report.Trace) < 4 || report.Label != "Parked" || report.Reads[1].Fields[0].Value != "85" {
		t.Fatal(rec.Body.String())
	}
	if report.LogFile != strings.TrimSuffix(timeline, ".jsonl")+".obd.jsonl" {
		t.Fatal(report.LogFile, timeline)
	}
	plan := obd.DiagnosticPlan{Scope: "body-switches"}
	r, err := c.readDiagnostics(t.Context(), device, plan)
	if err != nil || len(r.Reads) != 1 || r.Reads[0].Status != "ok" || r.Reads[0].Fields[0].Value != "On" || r.LogFile != report.LogFile {
		t.Fatal(err, r)
	}
	waitFor(t, connected)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := c.readDiagnostics(ctx, device, plan); result <- err }()
	select {
	case <-waiting:
	case <-time.After(2 * time.Second):
		t.Fatal("module did not start")
	}
	if cmd := c.OBD().DiagnosticCommand; cmd != "21E2" {
		t.Fatalf("expected pending module request, got %q", cmd)
	}
	state := c.OBD()
	if state.Status != "module" || state.Inspection == nil || state.Inspection.Target != "40" || state.RateHz != 0 {
		t.Fatal(state)
	}
	if _, err := c.ReadSRS(t.Context(), device); err == nil {
		t.Fatal("overlapping SRS was allowed")
	}
	if _, err := c.readDiagnostics(t.Context(), device, plan); err == nil {
		t.Fatal("overlapping scan was allowed")
	}
	cancel()
	if err := <-result; err != context.Canceled {
		t.Fatal(err)
	}
	close(release)
	waitFor(t, connected)
	watch, err := c.readDiagnostics(t.Context(), device, obd.DiagnosticPlan{Scope: "watch", PIDs: []int{5}})
	if err != nil || len(watch.Reads) != 1 || watch.Reads[0].Fields[0].Value != "85" {
		t.Fatal(err, watch)
	}
	if c.State().Timeline.ID != timeline || !c.State().Recording || opens.Load() != 1 || restores.Load() != 3 || unexpected.Load() {
		t.Fatal("adapter, traffic or recording changed")
	}
	raw, err := os.ReadFile(filepath.Join(c.options.DataDir, "sessions", "diagnostics", report.LogFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{report.OperationID, r.OperationID, "context canceled", "21E2", "84F04061E2008077", `"direction":"tx"`, `"direction":"rx"`, `"target":"40"`, `"label":"Parked"`} {
		if !bytes.Contains(raw, []byte(want)) {
			t.Errorf("missing in journal: %s", want)
		}
	}
	if bytes.Count(raw, []byte(`"event":"result"`)) != 4 {
		t.Fatal("missing diagnostic result")
	}
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		if !json.Valid(line) {
			t.Fatalf("malformed journal event %s", line)
		}
	}
}
