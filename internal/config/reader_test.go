package config

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"testing"

	"github.com/acheronfail/prado_view/internal/protocol"
)

type fixtureWire struct {
	*bytes.Reader
	written bytes.Buffer
}

func (w *fixtureWire) Write(b []byte) (int, error) { return w.written.Write(b) }

func TestReaderNativeFramesContinueAfterUnsupportedParameter(t *testing.T) {
	t.Parallel()
	// Fixed captured frames: capability words, unsupported scalar102, then
	// record124's two-byte element probe. Each response includes its real checksum
	// byte; EchoFrame must consume the complete request echo before decoding it.
	requests := []string{"28032b", "08666e", "097c0085"}
	replies := []string{"53048024890084", "ca0110db", "5302fd0b5d"}
	var received, sent []byte
	for i, request := range requests {
		q, _ := hex.DecodeString(request)
		a, _ := hex.DecodeString(replies[i])
		received = append(received, q...)
		received = append(received, a...)
		sent = append(sent, q...)
	}
	wire := &fixtureWire{Reader: bytes.NewReader(received)}
	r := NewReader(&protocol.Client{Transport: wire, Echo: protocol.EchoFrame}, 0)
	queries := []Query{{3, -1, -1, true}, {102, -1, -1, false}, {124, 0, -1, false}}
	for _, query := range queries {
		if _, err := r.Read(context.Background(), query); err != nil {
			t.Fatal(err)
		}
	}
	results := r.Results()
	if !bytes.Equal(wire.written.Bytes(), sent) || wire.Len() != 0 || results[1].Available || !bytes.Equal(results[2].Data, []byte{0xfd, 0x0b}) {
		t.Fatalf("read sequence diverged: %+v, sent %x, unread %d", results, wire.written.Bytes(), wire.Len())
	}
}

type sourceFunc func(uint16, int, int, bool) ([]byte, error)

func (f sourceFunc) ReadParameter(record uint16, row, column int, vector bool) ([]byte, error) {
	return f(record, row, column, vector)
}

func TestReaderUnavailableDoesNotBecomeZero(t *testing.T) {
	t.Parallel()
	calls := 0
	r := NewReader(sourceFunc(func(record uint16, row, column int, vector bool) ([]byte, error) {
		calls++
		if record == 102 {
			return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
		}
		return []byte{0}, nil
	}), 0)
	unavailable, err := r.Read(context.Background(), Query{102, -1, -1, false})
	if err != nil || unavailable.Available || unavailable.Unavailable == "" {
		t.Fatalf("unsupported parameter: %+v, %v", unavailable, err)
	}
	zero, err := r.Read(context.Background(), Query{134, -1, -1, false})
	if err != nil || !zero.Available || len(zero.Data) != 1 || zero.Data[0] != 0 {
		t.Fatalf("supported zero: %+v, %v", zero, err)
	}
	_, err = r.Read(context.Background(), Query{330, -1, -1, false})
	if err != nil || calls != 2 || r.Results()[2].Available {
		t.Fatalf("legacy extended record attempted I/O: %d, %v", calls, err)
	}
}

func TestReaderStopsAfterTransactionFailure(t *testing.T) {
	t.Parallel()
	for _, failure := range []error{
		io.ErrUnexpectedEOF,
		&protocol.StatusError{Status: 0x96, Payload: []byte{0x10}},
		&protocol.StatusError{Status: 0xca, Payload: []byte{0x11}},
	} {
		calls := 0
		r := NewReader(sourceFunc(func(uint16, int, int, bool) ([]byte, error) {
			calls++
			return nil, failure
		}), 0)
		for _, query := range []Query{{3, -1, -1, true}, {121, -1, -1, false}} {
			if _, err := r.Read(context.Background(), query); !errors.Is(err, failure) {
				t.Fatalf("lost failure: %v", err)
			}
		}
		if calls != 1 || len(r.Results()) != 0 {
			t.Fatal("failed stream reused or incomplete result accepted")
		}
	}
}

func TestReaderCacheIsPerExportAndCoordinate(t *testing.T) {
	t.Parallel()
	calls := 0
	source := sourceFunc(func(uint16, int, int, bool) ([]byte, error) {
		calls++
		return []byte{byte(calls)}, nil
	})
	r := NewReader(source, 0)
	query := Query{203, 0, 1, false}
	first, _ := r.Read(context.Background(), query)
	first.Data[0] = 99
	results := r.Results()
	results[0].Data[0] = 98
	second, _ := r.Read(context.Background(), query)
	if second.Data[0] != 1 || calls != 1 {
		t.Fatal("cached result mutated or repeated")
	}
	for _, q := range []Query{{203, 0, 2, false}, {203, 1, 1, false}, {203, 0, -1, true}} {
		if _, err := r.Read(context.Background(), q); err != nil {
			t.Fatal(err)
		}
	}
	fresh, _ := NewReader(source, 0).Read(context.Background(), query)
	if calls != 5 || fresh.Data[0] != 5 {
		t.Fatal("coordinates conflated or stale value reused across exports")
	}
}

func TestReaderCancellationAndInvalidQueryDoNotTouchSource(t *testing.T) {
	t.Parallel()
	calls := 0
	r := NewReader(sourceFunc(func(uint16, int, int, bool) ([]byte, error) {
		calls++
		return nil, nil
	}), 0)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Read(ctx, Query{3, -1, -1, true}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, query := range []Query{{3, -2, -1, true}, {3, -1, 0, false}, {511, -1, -1, true}} {
		if _, err := r.Read(context.Background(), query); err == nil {
			t.Fatal("invalid query accepted")
		}
	}
	if calls != 0 {
		t.Fatal("source accessed")
	}
}
