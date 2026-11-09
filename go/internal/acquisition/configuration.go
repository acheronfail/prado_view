package acquisition

import (
	"context"
	"fmt"

	"aeb.local/client/internal/config"
)

func (s *Session) CanSaveConfiguration() bool {
	return !s.closed && s.streamUsable && s.identification == "0038340b" && s.client.Version == 0 && !s.injectorDirty && !s.fuelPulseOwned
}

// ExportConfiguration runs only on the acquisition owner, between samples.
// No configuration writes are performed. A transport error makes further
// polling unsafe; aligned unsupported replies and format errors do not.
func (s *Session) ExportConfiguration(ctx context.Context, name string) ([]byte, error) {
	result, err := s.InspectConfiguration(ctx, name)
	return result.Data, err
}
func (s *Session) InspectConfiguration(ctx context.Context, name string) (config.Readback, error) {
	if !s.CanSaveConfiguration() {
		return config.Readback{}, fmt.Errorf("configuration saving is unavailable; finish any injector or bank override first")
	}
	reads := config.NewReader(s.client, s.client.Version)
	doc, err := config.ReadDocument(ctx, reads, s.identification, name)
	if reads.Err() != nil {
		return config.Readback{}, s.failControl(err)
	}
	if err != nil {
		return config.Readback{}, err
	}
	// Runtime endpoint references are measured separately: AEB omits18 from .ml8.
	// Only the supported custom-level workspace needs this optional read.
	if level, e := config.ReadLevelSensor(doc, nil); e == nil && level.CanEdit && level.Custom {
		reference, e := reads.Read(ctx, config.Query{Record: 18, Row: -1, Column: -1})
		if e != nil {
			if reads.Err() != nil {
				return config.Readback{}, s.failControl(e)
			}
			return config.Readback{}, e
		}
		if reference.Available {
			if _, e = config.DecodeLevelRange(reference.Data); e != nil {
				return config.Readback{}, s.failControl(e)
			}
		}
	}

	data, err := config.EncodeDocument(doc)
	return config.Readback{Data: data, Reads: reads.Results()}, err
}
