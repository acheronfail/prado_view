package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

type extraInjectionProfilePeer struct {
	*changeoverPeer
	flags   []byte
	corrupt bool
}

func (p *extraInjectionProfilePeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case (b[0] == 8 || b[0] == 40) && b[1] == 3:
		payload = bytes.Clone(p.flags)
		if p.corrupt && p.finalizations > 0 {
			payload[1] ^= 2
		}
	case b[0] == 0x34 && b[1] == 3:
		if len(b) != 7 {
			panic("unexpected flag write")
		}
		p.flags = bytes.Clone(b[2:6])
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.changeoverPeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestExtraInjectionFlagOwnerBackupRaceAndReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &extraInjectionProfilePeer{changeoverPeer: base, flags: []byte{0x80, 0x24, 0x89, 0}, corrupt: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			doc, e := config.OpenDocument(before.Data)
			if e != nil {
				t.Fatal(e)
			}
			for i := range doc {
				if doc[i].Name == "Generale" {
					for j := range doc[i].Entries {
						if doc[i].Entries[j].Key == "Flag1" {
							doc[i].Entries[j].Value = "9856"
						}
					}
				}
			}
			target, e := config.EncodeDocument(doc)
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(base.writes) != 0 {
					t.Fatal("write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("original backup differs", e)
				}
				backed = true
				if kind == "race" {
					p.flags[1] ^= 2
				}
				return "extra-filter-before.ml8", nil
			})
			if !backed {
				t.Fatal("no backup", e)
			}
			if kind == "race" {
				if e == nil || len(base.writes) != 0 {
					t.Fatal("stale flags allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("bad flag readback accepted", e)
				}
				return
			}
			if e != nil || !bytes.Equal(p.flags, []byte{0x80, 0x26, 0x89, 0}) || len(base.writes) != 2 || base.writes[0][1] != 3 || base.writes[1][1] != 30 {
				t.Fatal("flags/date order or siblings", e, base.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete readback", e)
			}
		})
	}
}
