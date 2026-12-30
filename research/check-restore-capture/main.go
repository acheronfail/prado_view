// Check a private AEB restore capture offline without printing calibration values.
package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/replay"
)

type writeSummary struct {
	Record       byte `json:"record"`
	Acknowledged int  `json:"acknowledged"`
	Unsupported  int  `json:"unsupported"`
}
type lifecycle struct {
	FirstTransaction        int            `json:"first_transaction"`
	FinalisationTransaction int            `json:"finalisation_transaction"`
	Writes                  int            `json:"writes"`
	Acknowledged            int            `json:"acknowledged"`
	Unsupported             int            `json:"unsupported"`
	Records                 []writeSummary `json:"records"`
	ReconnectVerified       bool           `json:"reconnect_verified"`
}
type report struct {
	Transactions int         `json:"transactions"`
	Rejected     int         `json:"rejected"`
	BulkLoads    []lifecycle `json:"bulk_loads"`
	Comparison   string      `json:"configuration_comparison"`
}

func analyse(r replay.Result) (report, error) {
	out := report{Transactions: len(r.Transactions), Rejected: r.Rejected, BulkLoads: []lifecycle{}}
	if r.Rejected != 0 {
		return out, fmt.Errorf("capture contains %d rejected transactions", r.Rejected)
	}
	start := -1
	for i, t := range r.Transactions {
		q, err := hex.DecodeString(t.Request)
		if err != nil {
			return out, err
		}
		// Native mode0x10 begins by clearing matrix204. Metadata-only saves also
		// finalise/reconnect and must not be mistaken for configuration restores.
		if start < 0 && len(q) == 7 && q[0] == 0x14 && q[1] == 204 && q[2] == 0 && q[3] == 0 {
			start = i
		}
		if start < 0 || t.Request != "01120013" {
			continue
		}
		if t.Status != 0x53 || t.Payload != "" {
			return out, fmt.Errorf("finalisation was not acknowledged")
		}
		load := lifecycle{FirstTransaction: start, FinalisationTransaction: i, Records: []writeSummary{}}
		by := map[byte]*writeSummary{}
		for _, tx := range r.Transactions[start:i] {
			b, e := hex.DecodeString(tx.Request)
			if e != nil {
				return out, e
			}
			if len(b) < 3 || (b[0]&0xf0 != 0x10 && b[0]&0xf0 != 0x30) {
				continue
			}
			load.Writes++
			record := b[1]
			count := by[record]
			if count == nil {
				count = &writeSummary{Record: record}
				by[record] = count
			}
			switch {
			case tx.Status == 0x53 && tx.Payload == "":
				load.Acknowledged++
				count.Acknowledged++
			case tx.Status == 0xca && tx.Payload == "10":
				load.Unsupported++
				count.Unsupported++
			default:
				return out, fmt.Errorf("unexpected write response at record %d", record)
			}
		}
		for n := 0; n < 256; n++ {
			if count := by[byte(n)]; count != nil {
				load.Records = append(load.Records, *count)
			}
		}
		if i+3 >= len(r.Transactions) {
			return out, fmt.Errorf("capture ends before reconnect")
		}
		disconnect, connect, version := r.Transactions[i+1], r.Transactions[i+2], r.Transactions[i+3]
		load.ReconnectVerified = disconnect.Request == "000101" && disconnect.Status == 0x96 && disconnect.Payload == "" && connect.Request == "01003a3b" && connect.Status == 0x53 && connect.Payload == "" && version.Request == "002525" && version.Status == 0xca && version.Payload == "10"
		if !load.ReconnectVerified {
			return out, fmt.Errorf("unexpected reconnect sequence")
		}
		out.BulkLoads = append(out.BulkLoads, load)
		start = -1
	}
	if start >= 0 {
		return out, fmt.Errorf("unfinished bulk load")
	}
	if len(out.BulkLoads) == 0 {
		return out, fmt.Errorf("no complete bulk load found")
	}
	return out, nil
}
func compareFiles(before, after []byte) (string, error) {
	cmp, err := config.CompareConfigurations(before, after)
	if err != nil {
		return "", err
	}
	for _, d := range cmp.Differences {
		if d.Section != "Generale" || d.Key != "DescrizAuto" {
			return "", fmt.Errorf("post-load settings differ at %s.%s", d.Section, d.Key)
		}
	}
	if len(cmp.Differences) == 0 {
		return "identical settings", nil
	}
	return "settings match except AEB save-name metadata (Generale.DescrizAuto)", nil
}
func run() error {
	input := flag.String("capture", "", "private serial JSONL")
	before := flag.String("before", "", "fresh configuration saved before loading")
	after := flag.String("after", "", "configuration saved after loading")
	output := flag.String("output", "", "new non-sensitive evidence JSON")
	flag.Parse()
	if *input == "" || *before == "" || *after == "" || *output == "" {
		return fmt.Errorf("--capture, --before, --after and --output are required")
	}
	f, err := os.Open(*input)
	if err != nil {
		return err
	}
	r, err := replay.Import(f)
	f.Close()
	if err != nil {
		return err
	}
	summary, err := analyse(r)
	if err != nil {
		return err
	}
	a, err := os.ReadFile(*before)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(*after)
	if err != nil {
		return err
	}
	summary.Comparison, err = compareFiles(a, b)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	err = enc.Encode(summary)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	fmt.Printf("%d valid transactions, %d complete bulk load(s), %s\n", summary.Transactions, len(summary.BulkLoads), summary.Comparison)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
