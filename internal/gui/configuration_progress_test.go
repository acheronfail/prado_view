package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"context"
	"testing"
)

func TestConfigurationProgressClearsOnSuccessAndFailure(t *testing.T) {
	c := testController(t)
	defer c.Close()
	ctx, finish := c.configurationProgress(context.Background())
	if c.State().ConfigurationProgress == nil {
		t.Fatal("read starts without progress")
	}
	// Use a failed read to exercise the real observer and deferred error cleanup.
	r := config.NewReader(configurationDemoSource{}, 0)
	_, _ = config.ReadDocument(ctx, r, "wrong-profile", "test.ml8")
	if p := c.State().ConfigurationProgress; p == nil || p.Stage != "Reading ECU" || p.Completed != 0 {
		t.Fatal(p)
	}
	finish()
	if c.State().ConfigurationProgress != nil {
		t.Fatal("progress survived failure")
	}
	ctx, finish = c.configurationProgress(context.Background())
	if _, err := newDemo().InspectConfiguration(ctx, "demo.ml8"); err != nil {
		t.Fatal(err)
	}
	if p := c.State().ConfigurationProgress; p == nil || p.Completed != p.Total {
		t.Fatal("success did not complete", p)
	}
	finish()
	if c.State().ConfigurationProgress != nil {
		t.Fatal("progress survived success")
	}
}
func TestPreviousSessionCannotPublishProgress(t *testing.T) {
	c := testController(t)
	defer c.Close()
	ctx, finish := c.configurationProgress(context.Background())
	c.mu.Lock()
	c.state.Session = "replacement"
	c.state.ConfigurationProgress = nil
	c.mu.Unlock()
	if _, err := newDemo().InspectConfiguration(ctx, "demo.ml8"); err != nil {
		t.Fatal(err)
	}
	finish()
	if c.State().ConfigurationProgress != nil {
		t.Fatal("old read affected replacement session")
	}
}
