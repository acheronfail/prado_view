package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"context"
	"time"
)

func (c *Controller) configurationProgress(ctx context.Context) (context.Context, func()) {
	c.mu.Lock()
	session := c.state.Session
	c.mu.Unlock()
	var last time.Time
	var previous config.Progress
	publish := func(p *config.Progress) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.state.Session != session {
			return
		}
		c.state.ConfigurationProgress = p
		c.sendLocked("state", c.state)
	}
	publish(&config.Progress{Stage: "Preparing ECU read"})
	observed := config.WithProgress(ctx, func(p config.Progress) {
		now := time.Now()
		if p.Stage == previous.Stage && p.Completed != 0 && p.Completed != p.Total && now.Sub(last) < 100*time.Millisecond {
			return
		}
		previous = p
		last = now
		publish(&p)
	})
	return observed, func() { publish(nil) }
}
