package config

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// ReadDocument assembles a complete configuration from one fresh read set.
// It performs no ECU writes. Field defaults are derived from original native
// initialization; previously saved car values are never a source of settings.
func ReadDocument(ctx context.Context, reader *Reader, identification, name string) (Document, error) {
	if err := reader.beginProgress(ctx); err != nil {
		return nil, err
	}
	doc, err := ReadNativeFields(ctx, reader, identification)
	if err != nil {
		return nil, err
	}
	components, err := ReadComponentFields(ctx, reader)
	if err != nil {
		return nil, err
	}
	sections := map[string]int{}
	for i, section := range doc {
		sections[section.Name] = i
	}
	for _, section := range components {
		index, ok := sections[section.Name]
		if !ok {
			sections[section.Name] = len(doc)
			doc = append(doc, section)
			continue
		}
		doc[index].Entries = append(doc[index].Entries, section.Entries...)
	}
	// These are producer/OS labels, not ECU calibration. The native description
	// and notes have already been collected from records53 and27.
	metadata := map[string]string{
		"Generale.Centralina":         "MODELLO_2568D",
		"Generale.NomeConfigurazione": filepath.Base(name),
		"Sez0000.Prt0001":             "PradoView",
		"Sez0000.Prt0002":             runtime.GOOS + " " + runtime.GOARCH,
	}
	if name == "" || strings.ContainsAny(name, "\r\n\x00") {
		return nil, fmt.Errorf("invalid configuration filename")
	}
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			if value, ok := metadata[doc[i].Name+"."+entry.Key]; ok {
				entry.Value = value
			}
		}
	}
	if _, err := doc.MarshalINI(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reader.notifyProgress(true)
	return doc, nil
}
