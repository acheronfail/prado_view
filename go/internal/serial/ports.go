package serial

import (
	goserial "go.bug.st/serial"
	"runtime"
	"strings"
)

func Ports() ([]string, error) {
	p, err := goserial.GetPortsList()
	result := []string{}
	for _, name := range p {
		if runtime.GOOS == "darwin" {
			lower := strings.ToLower(name)
			if !strings.HasPrefix(name, "/dev/cu.") || !strings.Contains(lower, "usb") && !strings.Contains(lower, "uart") && !strings.Contains(lower, "serial") {
				continue
			}
		}
		result = append(result, name)
	}
	return result, err
}
