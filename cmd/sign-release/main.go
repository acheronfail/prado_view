// Command sign-release signs the final release archives in CI.
package main

import (
	"log"
	"os"

	"github.com/acheronfail/prado_view/internal/updater"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: sign-release DIR VERSION")
	}
	if err := updater.SignRelease(os.Args[1], os.Args[2], os.Getenv("PRADOVIEW_UPDATE_PUBLIC_KEY"), os.Getenv("PRADOVIEW_UPDATE_SEED")); err != nil {
		log.Fatal(err)
	}
}
