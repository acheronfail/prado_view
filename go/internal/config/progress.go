package config

import (
	"context"
	"encoding/json"
)

// Progress counts completed unique configuration queries against the remaining
// read plan. Cached fields do not advance it, and failed reads never complete it.
type Progress struct {
	Stage     string `json:"stage"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
}
type progressKey struct{}
type progressStageKey struct{}

// ReportProgress reports a non-read stage on the same configuration stream.
func ReportProgress(ctx context.Context, p Progress) {
	if fn, ok := ctx.Value(progressKey{}).(func(Progress)); ok {
		fn(p)
	}
}

// WithProgress observes synchronous owner-side reads without adding serial I/O.
// The callback runs on the caller's goroutine and must return promptly.
func WithProgress(ctx context.Context, fn func(Progress)) context.Context {
	return context.WithValue(ctx, progressKey{}, fn)
}
func WithProgressStage(ctx context.Context, stage string) context.Context {
	return context.WithValue(ctx, progressStageKey{}, stage)
}

func (r *Reader) beginProgress(ctx context.Context) error {
	fn, _ := ctx.Value(progressKey{}).(func(Progress))
	if fn == nil {
		return nil
	}
	var schema nativeSchema
	if err := json.Unmarshal(nativeSchemaJSON, &schema); err != nil {
		return err
	}
	components, err := loadComponentSchema()
	if err != nil {
		return err
	}
	r.progress = fn
	r.pending = map[Query]bool{}
	r.completed = 0
	for _, q := range []Query{{121, -1, -1, false}, {3, -1, -1, true}, {134, -1, -1, false}, {194, -1, -1, true}, {21, -1, -1, false}, {53, -1, -1, true}, {371, 0, -1, false}} {
		r.pending[q] = true
	}
	for i := 0; i < 48; i++ {
		r.pending[Query{27, i, -1, false}] = true
	}
	for _, f := range schema.Fields {
		for _, s := range f.Sources {
			r.pending[s.Query] = true
		}
	}
	// ReadNativeFields accepts only protocol0, whose module-version query371 is
	// unavailable. Its component plan is therefore always the module0 profile.
	for _, p := range components.Profiles {
		if p.Module == 0 {
			for _, f := range p.Fields {
				r.pending[f.Source.Query] = true
			}
		}
	}
	for q := range r.cache {
		delete(r.pending, q)
	}
	r.progressStage, _ = ctx.Value(progressStageKey{}).(string)
	if r.progressStage == "" {
		r.progressStage = "Reading ECU"
	}
	r.notifyProgress(false)
	return nil
}
func (r *Reader) notifyProgress(done bool) {
	if r.progress == nil {
		return
	}
	// Reserve one unit for completing/validating the assembled document. No read
	// plan, early metadata exit, or cache hit may report 100% before success.
	completed := r.completed
	total := completed + len(r.pending) + 1
	if done {
		completed = total
	}
	r.progress(Progress{Stage: r.progressStage, Completed: completed, Total: total})
}
func (r *Reader) skipProgress(q Query) {
	if r.pending[q] {
		delete(r.pending, q)
		r.notifyProgress(false)
	}
}
