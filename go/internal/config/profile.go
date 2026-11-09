package config

import "strconv"

// Flag2 bit3 is the independently mutable master diagnosis switch. Native core
// read/write descriptors and file bindings match in both states (137 and129).
// All other bits remain strict profile requirements.
func ordinaryFlag2(n uint64) bool { return n & ^uint64(8) == 0x81 }
func ordinaryFlag2Text(value string) bool {
	n, err := strconv.ParseUint(value, 10, 16)
	return err == nil && ordinaryFlag2(n)
}
