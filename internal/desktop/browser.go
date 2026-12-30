//go:build !desktop || !cgo

package desktop

import (
	"context"
	"fmt"
)

const Available = false

func Open(context.Context, string, func(context.Context, string)) error {
	return fmt.Errorf("this build has no native webview; build with -tags desktop or use --browser")
}
