package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type configurationReader interface {
	CanSaveConfiguration() bool
	ExportConfiguration(context.Context, string) ([]byte, error)
}
type configurationResult struct {
	levelCapture *levelCaptureRequest
	restore      *configurationRestore
	name         string
	data         []byte
	inspect      bool
	reads        []config.ReadResult
	expected     *config.Changeover
	desired      *config.Changeover
	backup       string
}

// SaveConfiguration queues ECU reads on the recording owner and saves only a
// complete file. An exclusive create avoids replacing any existing backup.
func (c *Controller) SaveConfiguration(ctx context.Context, session string) (string, error) {
	result := &configurationResult{name: "PradoView-" + time.Now().Format("2006-01-02_15-04-05.000000000") + ".ml8"}
	if err := c.queueAction(ctx, session, injectorRequest{ctx: ctx, configuration: result, reply: make(chan error, 1)}); err != nil {
		return "", err
	}
	if len(result.data) == 0 {
		return "", fmt.Errorf("ECU returned no configuration")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return c.saveConfigurationBytes(result.name, result.data)
}
func (c *Controller) saveConfigurationBytes(name string, data []byte) (string, error) {
	if err := os.MkdirAll(c.options.ExportDir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(c.options.ExportDir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		f.Close()
		if !complete {
			os.Remove(path)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return "", err
	}
	if err = f.Sync(); err != nil {
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	complete = true
	return path, nil
}
