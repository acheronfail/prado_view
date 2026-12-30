package main

import (
	"github.com/acheronfail/prado_view/internal/replay"
	"testing"
)

func tx(request string, status byte, payload string) replay.Transaction {
	return replay.Transaction{Request: request, Status: status, Payload: payload}
}
func fixture() replay.Result {
	return replay.Result{Transactions: []replay.Transaction{
		// Saving the file also finalises: this is not a bulk load.
		tx("01120013", 0x53, ""),
		tx("14cc00000000e0", 0xca, "10"),
		tx("11111f41", 0x53, ""),
		tx("01120013", 0x53, ""),
		tx("000101", 0x96, ""),
		tx("01003a3b", 0x53, ""),
		tx("002525", 0xca, "10"),
	}}
}
func TestDistinguishesBulkRestoreFromMetadataSave(t *testing.T) {
	r, e := analyse(fixture())
	if e != nil {
		t.Fatal(e)
	}
	if len(r.BulkLoads) != 1 {
		t.Fatal(r)
	}
	b := r.BulkLoads[0]
	if b.FirstTransaction != 1 || b.Writes != 2 || b.Acknowledged != 1 || b.Unsupported != 1 || !b.ReconnectVerified {
		t.Fatal(b)
	}
}
func TestIncompleteRejectedOrUnexpectedResponsesFailEvidence(t *testing.T) {
	for _, kind := range []string{"rejected", "truncated", "missing-finalisation", "write-error", "finalisation-error", "connect-error"} {
		t.Run(kind, func(t *testing.T) {
			r := fixture()
			switch kind {
			case "rejected":
				r.Rejected = 1
			case "truncated":
				r.Transactions = r.Transactions[:6]
			case "missing-finalisation":
				r.Transactions = r.Transactions[:3]
			case "write-error":
				r.Transactions[2].Status = 0x96
			case "finalisation-error":
				r.Transactions[3].Status = 0xca
			case "connect-error":
				r.Transactions[5].Status = 0xca
			}
			if _, e := analyse(r); e == nil {
				t.Fatal("accepted", kind)
			}
		})
	}
}
