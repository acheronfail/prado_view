// check-config-codec verifies byte-exact re-encoding of an existing AEB file.
// Usage: go run ./research/check-config-codec Resources.dll saved.ml8
// It never loads the DLL or writes either input file.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/acheronfail/prado_view/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: check-config-codec Resources.dll saved.ml8")
	}
	key, err := config.FileKey(os.Args[1])
	if err != nil {
		return err
	}
	original, err := os.ReadFile(os.Args[2])
	if err != nil {
		return err
	}
	plain, err := config.Decode(original, key)
	if err != nil {
		return err
	}
	doc, err := config.ParseDocument(plain)
	if err != nil {
		return err
	}
	serialized, err := doc.MarshalINI()
	if err != nil {
		return err
	}
	if !bytes.Equal(plain, serialized) {
		return fmt.Errorf("ordered INI serialization differs from AEB")
	}
	encoded, err := config.EncodeDocument(doc)
	if err != nil {
		return err
	}
	if !bytes.Equal(original, encoded) {
		return fmt.Errorf("re-encoding differs: original %d bytes, encoded %d bytes", len(original), len(encoded))
	}
	f, err := config.Parse(plain)
	if err != nil {
		return err
	}
	settings := 0
	for _, section := range f.Sections {
		settings += len(section)
	}
	fmt.Printf("Byte-exact match: %d bytes, %d sections, %d settings; SHA-256 %x\n", len(encoded), len(f.Sections), settings, sha256.Sum256(encoded))
	return nil
}
