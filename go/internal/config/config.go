// Package config reads the INI configuration saved by AEB2001N.
package config

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"fmt"
	"os"
	"strings"
)

// FileKey reconstructs only the file-format key used by this app release.
// Resources.dll is read as data and never loaded or executed. Requiring the
// exact researched binary prevents silently using addresses from another build.
func FileKey(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e" {
		return nil, fmt.Errorf("unsupported Resources.dll build")
	}
	f, err := pe.NewFile(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// _InitPers 4016c8 decodes source 50717e to _GetPass's destination.
	const rva = 0x10717e
	for _, s := range f.Sections {
		if rva < s.VirtualAddress || rva+17 > s.VirtualAddress+s.Size {
			continue
		}
		data, err := s.Data()
		if err != nil {
			return nil, err
		}
		src := data[rva-s.VirtualAddress:][:17]
		key := []byte{src[0]}
		for _, x := range src[1:] {
			next := x + key[len(key)-1]
			if next == 0 {
				return key, nil
			}
			key = append(key, next)
		}
		return nil, fmt.Errorf("unterminated file-format key")
	}
	return nil, fmt.Errorf("file-format key source absent")
}

// Decode implements native 4ff7a0's XOR/feedback format. The Prt0 sections
// have a chained byte transform and two discarded lookahead bytes after CRLF.
// This format has no integrity checksum; Parse supplies structural validation.
func Decode(b, key []byte) ([]byte, error) {
	if !bytes.HasPrefix(b, []byte("ENCRYPTED_MLTP_FILE\r\n")) {
		return b, nil
	}
	if len(key) == 0 {
		return nil, fmt.Errorf("encrypted config requires --resources Resources.dll")
	}
	b = b[len("ENCRYPTED_MLTP_FILE\r\n"):]
	out := make([]byte, 0, len(b))
	normal := true
	var counter byte
	var hist [3]byte
	i := 0
	read := func() byte { v := b[i] ^ (key[i%len(key)] << uint(i%5)); i++; return v }
	for i < len(b) {
		v := read()
		if !normal {
			v ^= hist[2] ^ counter
			counter--
		}
		out = append(out, v)
		if hist == [3]byte{'P', 'r', 't'} && v == '0' && normal {
			normal = false
		}
		if hist[2] == '\r' && v == '\n' && !normal {
			normal = true
			if len(b)-i < 2 {
				return nil, fmt.Errorf("truncated config lookahead")
			}
			hist[2] = read()
			v = read()
		}
		hist = [3]byte{hist[1], hist[2], v}
	}
	if _, err := Parse(out); err != nil {
		return nil, err
	}
	return out, nil
}

type File struct {
	Model       string                       `json:"model"`
	Description string                       `json:"description"`
	Sections    map[string]map[string]string `json:"sections"`
}

func Parse(b []byte) (File, error) {
	f := File{Sections: map[string]map[string]string{}}
	scan := bufio.NewScanner(bytes.NewReader(b))
	section := ""
	line := 0
	for scan.Scan() {
		line++
		s := strings.TrimSpace(scan.Text())
		if s == "" || s == "DECRYPTED_MLTP_FILE" || strings.HasPrefix(s, ";") {
			continue
		}
		if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
			section = s[1 : len(s)-1]
			if f.Sections[section] == nil {
				f.Sections[section] = map[string]string{}
			}
			continue
		}
		k, v, ok := strings.Cut(s, "=")
		if !ok || section == "" || strings.TrimSpace(k) == "" {
			return f, fmt.Errorf("invalid configuration line %d", line)
		}
		for _, r := range s {
			if r < 32 && r != '\t' {
				return f, fmt.Errorf("invalid configuration byte on line %d", line)
			}
		}
		f.Sections[section][strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	if err := scan.Err(); err != nil {
		return f, err
	}
	f.Model = f.Sections["Generale"]["Centralina"]
	f.Description = f.Sections["Generale"]["DescrizAuto"]
	if f.Model == "" {
		return f, fmt.Errorf("configuration has no Generale.Centralina")
	}
	return f, nil
}
