package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/protocol"
)

// Readback carries per-query availability so inspection never presents an
// unsupported record's serialization fallback as a measured ECU setting.
type Readback struct {
	Data  []byte
	Reads []ReadResult
}

// Query is one native parameter read. Row/Column use -1 for an entire value.
// Keep vector and element reads distinct: the ECU can support one and reject
// the other, and a matrix element has two independent coordinates.
type Query struct {
	Record uint16 `json:"record"`
	Row    int    `json:"row"`
	Column int    `json:"column"`
	Vector bool   `json:"vector"`
}

type ParameterSource interface {
	ReadParameter(code uint16, row, column int, vector bool) ([]byte, error)
}

// ReadResult distinguishes a supported zero/empty value from an unavailable
// parameter. An unavailable value must be handled by the serializer's verified
// native default; it is never silently converted to zero here.
type ReadResult struct {
	Query
	Time        time.Time `json:"time"`
	Data        []byte    `json:"data,omitempty"`
	Available   bool      `json:"available"`
	Unavailable string    `json:"unavailable,omitempty"`
}

// Reader is a fresh, synchronous read set for a single configuration export.
// The acquisition owner must call it exclusively and provide a transport
// timeout. It neither opens a port nor writes configuration. Create a new Reader
// for every export so a previous export cannot supply stale calibration values.
type Reader struct {
	source        ParameterSource
	version       byte
	results       []ReadResult
	cache         map[Query]int
	failure       error
	progress      func(Progress)
	progressStage string
	pending       map[Query]bool
	completed     int
}

func NewReader(source ParameterSource, version byte) *Reader {
	return &Reader{source: source, version: version, cache: make(map[Query]int)}
}

func (r *Reader) Read(ctx context.Context, q Query) (ReadResult, error) {
	if err := ctx.Err(); err != nil {
		return ReadResult{}, err
	}
	if r.failure != nil {
		return ReadResult{}, r.failure
	}
	if q.Row < -1 || q.Row > 255 || q.Column < -1 || q.Column > 255 || (q.Column >= 0 && q.Row < 0) || q.Record > 510 || r.version > 2 {
		return ReadResult{}, fmt.Errorf("invalid configuration query %+v", q)
	}
	if index, ok := r.cache[q]; ok {
		return cloneResult(r.results[index]), nil
	}
	result := ReadResult{Query: q, Time: time.Now().UTC()}
	if r.version == 0 && q.Record >= 255 {
		result.Unavailable = "record requires extended protocol"
	} else {
		data, err := r.source.ReadParameter(q.Record, q.Row, q.Column, q.Vector)
		if err != nil {
			var status *protocol.StatusError
			// CA/10 is the complete, checksum-validated unsupported-parameter
			// envelope observed during AEB's configuration reads. Other errors,
			// including other statuses, stop this read set without retrying.
			if errors.As(err, &status) && status.Status == 0xca && len(status.Payload) == 1 && status.Payload[0] == 0x10 {
				result.Unavailable = "ECU does not support parameter"
			} else {
				r.failure = fmt.Errorf("read configuration record %d: %w", q.Record, err)
				return ReadResult{}, r.failure
			}
		} else {
			result.Available = true
			result.Data = append([]byte(nil), data...)
		}
	}
	r.cache[q] = len(r.results)
	r.results = append(r.results, result)
	if r.pending[q] {
		delete(r.pending, q)
		r.completed++
		r.notifyProgress(false)
	}
	return cloneResult(result), nil
}

// Err reports a transaction failure that prevents further use of the stream.
func (r *Reader) Err() error { return r.failure }

// Results returns only completed reads, in request order, with independent data
// buffers. It is evidence for an export, not an AEB configuration file.
func (r *Reader) Results() []ReadResult {
	results := make([]ReadResult, len(r.results))
	for i, result := range r.results {
		results[i] = cloneResult(result)
	}
	return results
}

func cloneResult(result ReadResult) ReadResult {
	result.Data = append([]byte(nil), result.Data...)
	return result
}
