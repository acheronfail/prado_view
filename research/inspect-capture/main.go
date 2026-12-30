// Inspect a device-scoped Wine capture without requiring a complete 1/4/5 triplet.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/acheronfail/prado_view/internal/replay"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func main() {
	if len(os.Args) != 4 {
		panic("usage: inspect-capture SERIAL.jsonl GO.jsonl OUTPUT.jsonl")
	}
	raw, err := os.ReadFile(os.Args[1])
	must(err)
	if i := bytes.LastIndexByte(raw, '\n'); i >= 0 {
		raw = raw[:i+1]
	}
	result, err := replay.Import(bytes.NewReader(raw))
	must(err)
	f, err := os.Open(os.Args[2])
	must(err)
	var baseline telemetry.Snapshot
	must(json.NewDecoder(f).Decode(&baseline))
	must(f.Close())
	out, err := os.OpenFile(os.Args[3], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	must(err)
	defer out.Close()
	enc := json.NewEncoder(out)
	var latest []telemetry.Main
	count := 0
	for _, t := range result.Transactions {
		must(enc.Encode(t))
		if t.Status != 0x53 || t.Request != "480149" {
			continue
		}
		b, err := hex.DecodeString(t.Payload)
		must(err)
		m, err := telemetry.DecodeMain(b, baseline.Timebase)
		must(err)
		if baseline.Context != nil {
			must(baseline.Context.Apply(&m))
		}
		latest = append(latest, m)
		if len(latest) > 3 {
			latest = latest[1:]
		}
		count++
	}
	summary := struct {
		Transactions, Rejected, MainPackets int
		Latest                              []telemetry.Main
	}{len(result.Transactions), result.Rejected, count, latest}
	b, err := json.Marshal(summary)
	must(err)
	fmt.Println(string(b))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
