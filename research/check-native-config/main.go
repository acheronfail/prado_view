// check-native-config compares Go's native-field assembly with isolated AEB
// execution on the same recorded replies. Inputs/values stay local; output is
// counts and differing field names only. It never opens a serial device.
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
)

type reply struct {
	data []byte
	err  error
}
type recording map[config.Query]reply

func (r recording) ReadParameter(record uint16, row, column int, vector bool) ([]byte, error) {
	q := config.Query{Record: record, Row: row, Column: column, Vector: vector}
	x, ok := r[q]
	if !ok {
		return nil, fmt.Errorf("query absent from recorded evidence: %+v", q)
	}
	return x.data, x.err
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: check-native-config transactions.jsonl native-values.json")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		return err
	}
	defer f.Close()
	replies := recording{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var tx struct {
			Request  string `json:"request_hex"`
			Response string `json:"response_hex"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &tx); err != nil {
			return err
		}
		req, err := hex.DecodeString(tx.Request)
		if err != nil {
			return err
		}
		if len(req) < 3 || protocol.Sum(req[:len(req)-1]) != req[len(req)-1] {
			return fmt.Errorf("invalid captured request")
		}
		op := req[0]
		if op != 8 && op != 9 && op != 10 && op != 40 && op != 41 {
			continue
		}
		q := config.Query{Record: uint16(req[1]), Row: -1, Column: -1, Vector: op&32 != 0}
		offset := 2
		if q.Record == 255 {
			if len(req) < 4 {
				return fmt.Errorf("short extended request")
			}
			q.Record += uint16(req[2])
			offset++
		}
		if op == 9 || op == 10 || op == 41 {
			if offset >= len(req)-1 {
				return fmt.Errorf("short indexed request")
			}
			q.Row = int(req[offset])
			offset++
		}
		if op == 10 {
			if offset >= len(req)-1 {
				return fmt.Errorf("short matrix request")
			}
			q.Column = int(req[offset])
		}
		response, err := hex.DecodeString(tx.Response)
		if err != nil {
			return err
		}
		data, decodeErr := protocol.DecodeResponse(response)
		if _, ok := replies[q]; !ok {
			replies[q] = reply{data, decodeErr}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	data, err := os.ReadFile(os.Args[2])
	if err != nil {
		return err
	}
	var expected []struct {
		Section string `json:"section"`
		Key     string `json:"key"`
		Value   any    `json:"value"`
	}
	if err := json.Unmarshal(data, &expected); err != nil {
		return err
	}
	want := map[string]string{}
	for _, field := range expected {
		value := fmt.Sprint(field.Value)
		if n, ok := field.Value.(float64); ok {
			integer := int64(n)
			if integer >= 0x80000000 {
				integer -= 0x100000000
			}
			value = strconv.FormatInt(integer, 10)
		}
		want[field.Section+"."+field.Key] = value
	}
	reader := config.NewReader(replies, 0)
	doc, err := config.ReadNativeFields(context.Background(), reader, "0038340b")
	if err != nil {
		return err
	}
	differences := []string{}
	matched := 0
	for _, section := range doc {
		for _, entry := range section.Entries {
			key := section.Name + "." + entry.Key
			if want[key] != entry.Value {
				differences = append(differences, key)
			} else {
				matched++
			}
		}
	}
	fmt.Printf("Native field comparison: %d match, %d differ, %d distinct queries\n", matched, len(differences), len(reader.Results()))
	for _, key := range differences {
		fmt.Println(key)
	}
	if len(differences) != 0 {
		return fmt.Errorf("Go assembly differs from original native execution")
	}
	return nil
}
