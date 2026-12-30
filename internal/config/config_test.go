package config

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDecodeNativeFeedbackAndLookahead(t *testing.T) {
	t.Parallel()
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
	// The decoder fixture deliberately has arbitrary discarded lookahead bytes.
	// Native 4ff709..4ff761 emits CRLF there instead.
	encoded, err := Encode(want, []byte("test"))
	native, _ := hex.DecodeString("2f8da9ce251787bcc50d7ee2934d5e009af5f4291aabf1f40536b2ddaa00019ce028cf871f52644d7e9cadcc3500dbe9ad5a")
	native = append([]byte("ENCRYPTED_MLTP_FILE\r\n"), native...)
	if err != nil || !bytes.Equal(encoded, native) {
		t.Fatalf("native encoding differs: %x, %v", encoded, err)
	}
	f, err := Parse(decoded)
	if err != nil || f.Model != "TEST" || f.Sections["Generale"]["Prt000"] != "7" {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err := Decode(b, nil); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestEncodeFeedbackAcrossLines(t *testing.T) {
	t.Parallel()
	plain := []byte("DECRYPTED_MLTP_FILE\r\n[Generale]\r\nCentralina=TEST\r\nPrt000=7\r\nPrt001=123\r\nValue=9\r\n")
	encoded, err := Encode(plain, []byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded, []byte("test"))
	if err != nil || !bytes.Equal(decoded, bytes.TrimPrefix(plain, []byte("DECRYPTED_MLTP_FILE\r\n"))) {
		t.Fatalf("feedback roundtrip: %q, %v", decoded, err)
	}
	for _, invalid := range [][]byte{
		[]byte("[Generale]\nCentralina=TEST\n"),
		[]byte("[Generale]\r\nCentralina=TEST\r\nPrt000=7"),
	} {
		if _, err := Encode(invalid, []byte("test")); err == nil {
			t.Fatalf("accepted invalid input %q", invalid)
		}
	}
	if _, err := Encode(plain, nil); err == nil {
		t.Fatal("accepted missing key")
	}
}

func TestMalformedConfig(t *testing.T) {
	t.Parallel()
	for _, b := range []string{"garbage", "[Generale]\nX=Y", "[Generale]\nCentralina=TEST\x00"} {
		if _, err := Parse([]byte(b)); err == nil {
			t.Fatalf("accepted %q", b)
		}
	}
}
