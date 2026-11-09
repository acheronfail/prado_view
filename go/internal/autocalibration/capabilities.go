package autocalibration

import "fmt"

// Capabilities retains an actual complete194 reply. The native predicate uses
// byte9/mask8 to choose the operation24 reset path for an active advanced mode;
// that bit alone does not establish availability of the advanced workflow.
type Capabilities struct {
	Raw                      [30]byte
	UsesAdvancedResetCommand bool
}

func DecodeCapabilities(payload []byte) (Capabilities, error) {
	var out Capabilities
	if len(payload) != len(out.Raw) {
		return out, fmt.Errorf("calibration capabilities require thirty bytes; received %d", len(payload))
	}
	copy(out.Raw[:], payload)
	out.UsesAdvancedResetCommand = out.Raw[9]&8 != 0
	return out, nil
}
