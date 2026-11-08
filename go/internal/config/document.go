package config

import (
	"bytes"
	"fmt"
	"strings"
)

// Document retains AEB's section and setting order. A map is insufficient for
// byte-compatible output: native TMemIniFile writes in insertion order.
type Document []Section

type Section struct {
	Name    string
	Entries []Entry
}

type Entry struct {
	Key   string
	Value string
}

// ParseDocument reads the canonical INI produced by AEB, preserving values and
// order. Parse remains the permissive reader for inspecting other INI files.
func ParseDocument(plain []byte) (Document, error) {
	plain = bytes.TrimPrefix(plain, []byte("DECRYPTED_MLTP_FILE\r\n"))
	if !bytes.HasSuffix(plain, []byte("\r\n")) {
		return nil, fmt.Errorf("configuration must end with CRLF")
	}
	var doc Document
	for _, line := range strings.Split(string(plain), "\r\n") {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			doc = append(doc, Section{Name: line[1 : len(line)-1]})
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || len(doc) == 0 {
			return nil, fmt.Errorf("invalid ordered configuration line")
		}
		doc[len(doc)-1].Entries = append(doc[len(doc)-1].Entries, Entry{key, value})
	}
	if _, err := doc.MarshalINI(); err != nil {
		return nil, err
	}
	return doc, nil
}

// MarshalINI writes AEB's canonical CRLF format without blank separator lines. It refuses duplicate or ambiguous names and multiline values rather
// than allowing a generated setting to inject another setting or section.
func (doc Document) MarshalINI() ([]byte, error) {
	var out strings.Builder
	sections := map[string]bool{}
	for _, section := range doc {
		name := section.Name
		if !validName(name) || strings.ContainsAny(name, "[]") || sections[strings.ToLower(name)] {
			return nil, fmt.Errorf("invalid or duplicate configuration section %q", name)
		}
		sections[strings.ToLower(name)] = true
		fmt.Fprintf(&out, "[%s]\r\n", name)
		keys := map[string]bool{}
		for _, entry := range section.Entries {
			if !validName(entry.Key) || strings.ContainsAny(entry.Key, "=[];") || keys[strings.ToLower(entry.Key)] {
				return nil, fmt.Errorf("invalid or duplicate configuration key %q", entry.Key)
			}
			if !validText(entry.Value) {
				return nil, fmt.Errorf("invalid configuration value for %s.%s", name, entry.Key)
			}
			keys[strings.ToLower(entry.Key)] = true
			fmt.Fprintf(&out, "%s=%s\r\n", entry.Key, entry.Value)
		}
	}
	plain := []byte(out.String())
	if _, err := Parse(plain); err != nil {
		return nil, err
	}
	return plain, nil
}

func validName(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && validText(s)
}

func validText(s string) bool {
	for _, r := range s {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}
