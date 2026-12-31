package gui

import (
	"errors"
	"net/http"
	"sync"

	"github.com/acheronfail/prado_view/internal/updater"
)

type DesktopUpdates struct {
	Startup string
	Restart func(func(bool))
}

func (c *Controller) updateIdleLocked() bool {
	return !c.closed && !active(c.state.Status) && c.cancel == nil && c.recording == nil && c.obdCancel == nil
}

func updateRoutes(mux *http.ServeMux, c *Controller) {
	u := c.options.Updates
	var started sync.Once
	mux.HandleFunc("GET /api/updates", func(w http.ResponseWriter, r *http.Request) {
		if u == nil {
			jsonOut(w, struct{}{})
			return
		}
		started.Do(func() {
			if u.Startup != "" {
				updater.Started(u.Startup == updater.RestartFlag)
			}
		})
		jsonOut(w, map[string]any{"current": updater.Version, "failed": u.Startup == updater.FailedFlag})
	})
	if u == nil {
		return
	}
	var mu sync.Mutex
	var pending *updater.Release
	mux.HandleFunc("POST /api/updates/check", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		release, err := updater.Check(r.Context(), updater.Version)
		if err != nil {
			fail(w, 502, err)
			return
		}
		pending = release
		var version string
		if release != nil {
			version = release.Version
		}
		jsonOut(w, map[string]string{"version": version})
	})
	mux.HandleFunc("POST /api/updates/install/{version}", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if pending == nil || pending.Version != r.PathValue("version") {
			fail(w, 409, errors.New("check for updates again"))
			return
		}
		busy := errors.New("disconnect both adapters and stop recording before updating")
		c.mu.Lock()
		idle := c.updateIdleLocked()
		c.mu.Unlock()
		if !idle {
			fail(w, 409, busy)
			return
		}
		report := func(progress updater.Progress) {
			c.mu.Lock()
			c.sendLocked("update-progress", progress)
			c.mu.Unlock()
		}
		stage, err := pending.Prepare(r.Context(), report)
		if err != nil {
			fail(w, 502, err)
			return
		}
		report(updater.Progress{Phase: "restart"})
		finish, err := stage.Start()
		if err != nil {
			stage.Discard()
			fail(w, 500, err)
			return
		}
		// A connection can start during download. Reserve shutdown under the
		// same lock as Start and ConnectOBD before committing to a restart.
		c.mu.Lock()
		if !c.updateIdleLocked() || r.Context().Err() != nil {
			c.mu.Unlock()
			finish(false)
			fail(w, 409, busy)
			return
		}
		c.closed = true
		u.Restart(finish)
		c.mu.Unlock()
		pending = nil
		w.WriteHeader(http.StatusAccepted)
	})
}
