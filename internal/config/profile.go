package config

import "strconv"

// Native core layout audit covers768 ordinary contexts including gas-temperature
// changeover mask2 and the sixteen diagnosis/contribution/idle-petrol/partial-petrol
// states; component conversions do not read these flag words. Bit0 remains required; unrelated
// bits remain strict profile gates. Read compatibility does not authorize a
// mode change: restore comparison separately validates each changed flag.
func ordinaryFlag2(n uint64) bool { return n & ^uint64(0x218a) == 1 }
func ordinaryFlag2Text(value string) bool {
	n, err := strconv.ParseUint(value, 10, 16)
	return err == nil && ordinaryFlag2(n)
}
