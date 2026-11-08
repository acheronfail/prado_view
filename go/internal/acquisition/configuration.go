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
	if !s.CanSaveConfiguration() {
		return nil, fmt.Errorf("configuration saving is unavailable; finish any injector or bank override first")
	}
	reads := config.NewReader(s.client, s.client.Version)
	doc, err := config.ReadDocument(ctx, reads, s.identification, name)
	if reads.Err() != nil {
		return nil, s.failControl(err)
	}
	if err != nil {
		return nil, err
	}
	return config.EncodeDocument(doc)
}
