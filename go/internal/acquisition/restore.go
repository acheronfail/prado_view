package acquisition

import (
	"aeb.local/client/internal/config"
	"aeb.local/client/internal/telemetry"
	"context"
	"fmt"
)

// RestoreConfiguration loads a complete file only when ALL its differences can
// be expressed using independently verified scalar writes. Bulk restore remains
// unavailable: never apply a supported subset of an otherwise different file.
func (s *Session) RestoreConfiguration(ctx context.Context, expected, target []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if config.IsDemoConfiguration(target) {
		return config.Readback{}, fmt.Errorf("demo settings cannot be loaded into a vehicle ECU")
	}
	old, desired, err := config.RestoreSettings(expected, target)
	if err != nil {
		return config.Readback{}, err
	}
	checkBefore := func(fresh config.Readback) error {
		cmp, err := config.CompareConfigurations(expected, fresh.Data)
		if err != nil {
			return err
		}
		if len(cmp.Differences) > 0 {
			return fmt.Errorf("ECU configuration changed; compare the file again before loading")
		}
		return nil
	}
	checkAfter := func(fresh config.Readback) error {
		cmp, err := config.CompareConfigurations(fresh.Data, target)
		if err != nil {
			return err
		}
		if len(cmp.Differences) > 0 {
			return fmt.Errorf("loaded configuration did not match full readback")
		}
		return nil
	}
	return s.applyChangeover(ctx, old, desired, preserve, "restore_configuration", checkBefore, checkAfter)
}
