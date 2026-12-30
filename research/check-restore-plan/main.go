// check-restore-plan tests a real saved AEB file against recorded reads offline.
// Unobserved queries are explicitly reported, never claimed as vehicle evidence.
package main

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/replay"
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
)

type reply struct {
	data []byte
	err  error
}
type source struct {
	observed map[config.Query]reply
	missing  map[config.Query]bool
}

func (s source) ReadParameter(record uint16, row, column int, vector bool) ([]byte, error) {
	q := config.Query{Record: record, Row: row, Column: column, Vector: vector}
	if x, ok := s.observed[q]; ok {
		return x.data, x.err
	}
	s.missing[q] = true
	return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
}

type summary struct {
	ObservedQueries   int            `json:"observed_queries"`
	UnobservedQueries []config.Query `json:"unobserved_queries_simulated_unavailable"`
	Differences       int            `json:"differences"`
	Unavailable       int            `json:"unavailable_differences"`
	Blocked           int            `json:"blocked_differences"`
	PlannedWrites     []config.Query `json:"planned_writes_all_have_observed_reads"`
	Note              string         `json:"scope"`
}

func run() error {
	capture := flag.String("capture", "", "private Wine serial JSONL")
	target := flag.String("target", "", "private original AEB .ml8")
	output := flag.String("output", "", "new value-free validation report")
	flag.Parse()
	if *capture == "" || *target == "" || *output == "" {
		return fmt.Errorf("--capture, --target and --output are required")
	}
	f, e := os.Open(*capture)
	if e != nil {
		return e
	}
	r, e := replay.Import(f)
	f.Close()
	if e != nil {
		return e
	}
	if r.Rejected != 0 {
		return fmt.Errorf("rejected capture frames")
	}
	s := source{observed: map[config.Query]reply{}, missing: map[config.Query]bool{}}
	for _, t := range r.Transactions {
		q, e := hex.DecodeString(t.Request)
		if e != nil {
			return e
		}
		if len(q) < 3 {
			continue
		}
		op := q[0]
		if op != 8 && op != 9 && op != 10 && op != 40 && op != 41 {
			continue
		}
		key := config.Query{Record: uint16(q[1]), Row: -1, Column: -1, Vector: op&32 != 0}
		at := 2
		if key.Record == 255 {
			if len(q) < 4 {
				return fmt.Errorf("short extended read")
			}
			key.Record += uint16(q[at])
			at++
		}
		if op == 9 || op == 10 || op == 41 {
			if at >= len(q)-1 {
				return fmt.Errorf("short indexed read")
			}
			key.Row = int(q[at])
			at++
		}
		if op == 10 {
			if at >= len(q)-1 {
				return fmt.Errorf("short matrix read")
			}
			key.Column = int(q[at])
		}
		if _, ok := s.observed[key]; ok {
			continue
		}
		b, e := hex.DecodeString(t.Response)
		if e != nil {
			return e
		}
		data, err := protocol.DecodeResponse(b)
		s.observed[key] = reply{data, err}
	}
	reader := config.NewReader(s, 0)
	doc, e := config.ReadDocument(context.Background(), reader, "0038340b", "recorded-read-fixture.ml8")
	if e != nil {
		return e
	}
	data, e := config.EncodeDocument(doc)
	if e != nil {
		return e
	}
	saved, e := os.ReadFile(*target)
	if e != nil {
		return e
	}
	readback := config.Readback{Data: data, Reads: reader.Results()}
	cmp, e := config.CompareRestoreConfigurations(data, saved, readback.Reads)
	if e != nil {
		return e
	}
	plan, e := config.PlanRestore(readback, saved)
	if e != nil {
		return e
	}
	report := summary{ObservedQueries: len(s.observed), Differences: len(cmp.Differences), Unavailable: cmp.Unavailable, Blocked: cmp.Blocked, UnobservedQueries: []config.Query{}, PlannedWrites: []config.Query{}, Note: "Offline compatibility/plan check, not a vehicle write. Unobserved query replies are simulated unavailable; only planned writes with observed available baseline reads are accepted."}
	for q := range s.missing {
		report.UnobservedQueries = append(report.UnobservedQueries, q)
	}
	sort.Slice(report.UnobservedQueries, func(i, j int) bool {
		return fmt.Sprint(report.UnobservedQueries[i]) < fmt.Sprint(report.UnobservedQueries[j])
	})
	for _, w := range plan.Writes {
		if _, ok := s.observed[w.Query]; !ok || s.missing[w.Query] {
			return fmt.Errorf("plan depends on unobserved data")
		}
		report.PlannedWrites = append(report.PlannedWrites, w.Query)
	}
	out, e := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	e = enc.Encode(report)
	closeErr := out.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	fmt.Printf("%d differences: %d unavailable, %d blocked; %d operations use observed baseline reads; %d other reads unobserved\n", report.Differences, report.Unavailable, report.Blocked, len(report.PlannedWrites), len(report.UnobservedQueries))
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
