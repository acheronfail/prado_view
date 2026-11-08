// Package inspect reports local PE metadata without loading or executing code.
package inspect

import (
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

type Report struct {
	Path                 string   `json:"path"`
	SHA256               string   `json:"sha256"`
	Machine              string   `json:"machine"`
	Managed              bool     `json:"managed"`
	Markers              []string `json:"markers"`
	CommunicationImports []string `json:"communication_imports"`
}

func File(path string) (*Report, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := pe.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	hash := sha256.Sum256(b)
	r := &Report{Path: path, SHA256: hex.EncodeToString(hash[:]), Machine: fmt.Sprintf("0x%04x", f.Machine), Markers: []string{}, CommunicationImports: []string{}}
	switch h := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		r.Managed = h.NumberOfRvaAndSizes > 14 && h.DataDirectory[14].VirtualAddress != 0
	case *pe.OptionalHeader64:
		r.Managed = h.NumberOfRvaAndSizes > 14 && h.DataDirectory[14].VirtualAddress != 0
	}
	s := string(b)
	for _, marker := range []string{"fb:C++HOOK", "System::UnicodeString", "Vcl::Forms::TForm", "TProtoAeb", "TAebCom", "TAebFtdi", "TAebBth", "TAebTcp", "ftd2xx.dll"} {
		if strings.Contains(s, marker) {
			r.Markers = append(r.Markers, marker)
		}
	}
	imports, err := f.ImportedSymbols()
	if err != nil {
		return nil, err
	}
	for _, symbol := range imports {
		name := strings.SplitN(symbol, ":", 2)[0]
		if (strings.Contains(name, "Comm") && !strings.Contains(name, "CommandLine")) || name == "ReadFile" || name == "WriteFile" || name == "CreateFileW" || name == "CreateFileA" {
			r.CommunicationImports = append(r.CommunicationImports, symbol)
		}
	}
	return r, nil
}
