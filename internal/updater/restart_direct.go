//go:build !darwin || !cgo

package updater

import (
	"os"
	"time"
)

func restartInstalled(target, mode string) error {
	cmd := launchCommand(target, mode)
	if mode == FailedFlag {
		return cmd.Start()
	}
	return startAndWait(cmd, 60*time.Second)
}

func confirmRestart() {
	os.Stdout.Write([]byte{1})
}
