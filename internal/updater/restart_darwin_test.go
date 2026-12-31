//go:build darwin && cgo

package updater

import (
	"os"

	"github.com/acheronfail/prado_view/internal/updater/testdata/macapp"
)

func init() {
	if len(os.Args) == 2 && (os.Args[1] == RestartFlag || os.Args[1] == FailedFlag) {
		macapp.Start()
	}
}
