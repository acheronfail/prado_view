package acquisition

import (
	"context"
	"fmt"
	"time"

	"aeb.local/client/internal/telemetry"
)

func (s *Session) CanClearFaults() bool {
	return !s.closed && s.streamUsable && s.identification == "0038340b"
}

// ClearFaults requires a durable evidence callback BEFORE its first write.
// The acquisition owner invokes this method; it must not race Next or Close.
// Verified means acknowledged operations plus a fresh diagnosis, not a repair
// or a guarantee that an active fault will remain clear.
func (s *Session) ClearFaults(ctx context.Context, preserve func(telemetry.ECUAction) error) (err error) {
	event := telemetry.ECUAction{Kind: "diagnosis_action", Time: s.clock(), Operation: "clear_faults", Result: "rejected"}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	if !s.CanClearFaults() {
		return fmt.Errorf("fault clearing is unavailable for this ECU session")
	}
	if s.injectorDirty {
		return fmt.Errorf("restore the injector check before clearing faults")
	}
	if preserve == nil {
		return fmt.Errorf("fault clearing requires saved diagnosis evidence")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	before, e := s.readDiagnosis(ctx)
	if e != nil {
		if e == context.Canceled || e == context.DeadlineExceeded {
			return e
		}
		return s.failControl(e)
	}
	event.Before = before
	if before.GasOverrideMask == nil || *before.GasOverrideMask != 0 {
		return fmt.Errorf("restore selected injector overrides before clearing faults")
	}
	prepared := event
	prepared.Result = "prepared"
	if e = preserve(prepared); e != nil {
		return fmt.Errorf("save diagnosis before clearing: %w", e)
	}
	event.Result = "unverified"
	s.diagnosisAt = time.Time{}
	for index := byte(0); index < 5; index++ {
		if err = ctx.Err(); err != nil {
			return err
		}
		i := uint16(index)
		event.WriteAttempted = true
		event.Writes = append(event.Writes, telemetry.ActionWrite{Record: 29, Index: &i, Hex: "00", Time: s.clock()})
		if e = s.client.ClearFaultByte(index); e != nil {
			return s.failControl(e)
		}
		event.Writes[len(event.Writes)-1].Acknowledged = true
		if _, e = s.controlRead(context.Background(), 29, true, 5, &event); e != nil {
			return e
		}
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	event.Writes = append(event.Writes, telemetry.ActionWrite{Record: 78, Hex: "00", Time: s.clock()})
	if e = s.client.FinishFaultClear(); e != nil {
		return s.failControl(e)
	}
	event.Writes[len(event.Writes)-1].Acknowledged = true
	event.Acknowledged = true
	if _, e = s.controlRead(context.Background(), 78, false, 1, &event); e != nil {
		return e
	}
	after, e := s.readDiagnosis(context.Background())
	if e != nil {
		return s.failControl(e)
	}
	event.After = after
	event.Result = "verified"
	s.diagnosis = after
	s.diagnosisAt = time.Now()
	return nil
}
