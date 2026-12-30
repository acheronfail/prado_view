package gui

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
)

func verifySRSJournal(t *testing.T, dir, recording string, before, clear, after obd.SRSReport) {
	t.Helper()
	if after.LogFile != strings.TrimSuffix(recording, ".jsonl")+".srs.jsonl" {
		t.Fatal(after.LogFile, recording)
	}
	f, err := os.Open(filepath.Join(dir, "sessions", "diagnostics", after.LogFile))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var tx, rx strings.Builder
	var ack, comparison, cancelled, failed, label bool
	for {
		var event struct {
			Time                                        time.Time
			Event, Recording, Text, Hex, Outcome, Error string
			ID                                          string `json:"operation_id"`
			Step                                        string `json:"label"`
			Context                                     string `json:"context_error"`
			Report                                      obd.SRSReport
			Comparison                                  *srsComparison
			Changes                                     map[string]string `json:"frame_changes"`
		}
		err := dec.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if event.Time.IsZero() || event.ID == "" {
			t.Fatal("missing timestamp or operation")
		}
		if event.Event == "start" && event.Recording != recording {
			t.Fatal(event.Recording)
		}
		if event.ID == after.OperationID && event.Step == "Trial B" {
			label = true
		}
		if event.ID == clear.OperationID {
			switch event.Event {
			case "tx", "rx":
				b, err := hex.DecodeString(event.Hex)
				if err != nil || string(b) != event.Text {
					t.Fatal(event)
				}
				if event.Event == "tx" {
					tx.Write(b)
				} else {
					rx.Write(b)
				}
			case "result":
				ack = event.Outcome == "acknowledged" && event.Report.ClearRaw == "81F058541D\r>"
			}
		}
		if event.Context == "context canceled" {
			cancelled = true
		}
		if strings.Contains(event.Error, "NO DATA") {
			failed = true
		}
		if event.ID == after.OperationID && event.Event == "result" {
			p := event.Comparison
			comparison = p != nil && p.Before.SnapshotID == before.SnapshotID && p.Clear.OperationID == clear.OperationID && p.Clear.ClearRaw == clear.ClearRaw && p.Before.CapturedAt != "" && p.Clear.CapturedAt != "" && event.Report.CapturedAt != "" && event.Changes["13"] == "changed" && event.Changes["21E1"] == "unchanged" && event.Changes["21E2"] == "unchanged"
		}
	}
	if !ack || !comparison || !failed || !cancelled || !label || !strings.HasPrefix(tx.String(), "010D") || !strings.Contains(tx.String(), "010C") || !strings.HasSuffix(tx.String(), "13\r14\rATPC\r") || !strings.Contains(rx.String(), clear.ClearRaw) {
		t.Fatalf("ack=%t comparison=%t failed=%t cancelled=%t label=%t tx=%q rx=%q", ack, comparison, failed, cancelled, label, tx.String(), rx.String())
	}
}

func TestSRSJournalWriteFailureBlocksClear(t *testing.T) {
	var port bytes.Buffer
	p := diagnosticPort{ReadWriter: &port, log: &diagnosticLog{err: errors.New("disk full")}}
	if _, err := p.Write([]byte("14\r")); err == nil || port.Len() != 0 {
		t.Fatal("sent unlogged clear")
	}
}

func TestSRSJournalPartialAndNegativeReplies(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"7F 14", "unknown"},
		{"NO DATA\r>", "unknown"},
		{"83F0587F14116F\r>", "negative_response"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			c := testController(t)
			req := srsRequest{ctx: t.Context(), clearID: "before.json"}
			log, err := c.startSRSLog("test", req)
			if err != nil {
				t.Fatal(err)
			}
			var tx bytes.Buffer
			stream := struct {
				io.Reader
				io.Writer
			}{strings.NewReader(tc.raw), &tx}
			p := diagnosticPort{ReadWriter: stream, log: log}
			if _, err = p.Write([]byte("14\r")); err != nil {
				t.Fatal(err)
			}
			for {
				_, err = p.Read(make([]byte, 2))
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err = p.Write([]byte("ATPC\r")); err != nil {
				t.Fatal(err)
			}
			report := obd.SRSReport{ClearAttempted: true}
			if tc.want == "negative_response" {
				report.ClearReply = &obd.SRSRead{Request: "14", Negative: "11"}
			}
			failure := errors.New("not acknowledged")
			err = c.finishSRSLog(log, req, obd.SRSReport{SnapshotID: req.clearID}, &report, failure)
			if !errors.Is(err, failure) || report.ClearRaw != tc.raw || len(report.Trace) < 3 {
				t.Fatal(err, report)
			}
			data, err := os.ReadFile(filepath.Join(c.options.DataDir, "sessions", "diagnostics", report.LogFile))
			if err != nil {
				t.Fatal(err)
			}
			lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
			var result struct {
				Outcome string
				Report  obd.SRSReport
			}
			if err = json.Unmarshal(lines[len(lines)-1], &result); err != nil || result.Outcome != tc.want || result.Report.ClearRaw != tc.raw || result.Report.Error == "" {
				t.Fatal(err, result)
			}
		})
	}
}
