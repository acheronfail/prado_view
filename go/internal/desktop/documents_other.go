//go:build desktop && cgo && !darwin

package desktop

import "context"

func installOpenDocuments(context.Context, func(context.Context, string)) func() {
	return func() {}
}
