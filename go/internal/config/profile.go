package config

import "strconv"

// Native core load/read/write and component conversion agree across all sixteen
// diagnosis/contribution/idle-petrol/partial-petrol states. Bit0 remains required; unrelated
// bits remain strict profile gates. Read compatibility does not authorize a
// mode change: restore comparison separately validates each changed flag.
func ordinaryFlag2(n uint64) bool { return n & ^uint64(0x2188) == 1 }
func ordinaryFlag2Text(value string) bool {
	n, err := strconv.ParseUint(value, 10, 16)
	return err == nil && ordinaryFlag2(n)
}
