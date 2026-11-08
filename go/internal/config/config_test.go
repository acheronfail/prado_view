package config

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDecodeNativeFeedbackAndLookahead(t *testing.T) {
	// Independent fixed vector includes a Prt0 feedback line followed by the
	// native format's two consumed lookahead bytes. No proprietary key needed.
	b, _ := hex.DecodeString("2f8da9ce251787bcc50d7ee2934d5e009af5f4291aabf1f40536b2ddaa00019ce028cf871f5264182c9cadcc3500dbe9ad5a")
	b = append([]byte("ENCRYPTED_MLTP_FILE\r\n"), b...)
	decoded, err := Decode(b, []byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("[Generale]\r\nCentralina=TEST\r\nPrt000=7\r\nValue=9\r\n")
	if !bytes.Equal(decoded, want) {
		t.Fatalf("got %q", decoded)
	}
	f, err := Parse(decoded)
	if err != nil || f.Model != "TEST" || f.Sections["Generale"]["Prt000"] != "7" {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err := Decode(b, nil); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestMalformedConfig(t *testing.T) {
	for _, b := range []string{"garbage", "[Generale]\nX=Y", "[Generale]\nCentralina=TEST\x00"} {
		if _, err := Parse([]byte(b)); err == nil {
			t.Fatalf("accepted %q", b)
		}
	}
}
