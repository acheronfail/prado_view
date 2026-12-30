package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLevelRangeWorkflowCapturesReviewsLoadsAndClears(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	session := waitLive(t, c).Session
	ctx := context.Background()
	before, e := c.InspectConfiguration(ctx, session)
	if e != nil {
		t.Fatal(e)
	}
	code := 4
	target, e := config.EditLevelSensor(before.Data, config.LevelSensorEdit{Sensor: &code})
	if e != nil {
		t.Fatal(e)
	}
	loaded, e := c.RestoreConfiguration(ctx, session, before.Data, target)
	if e != nil {
		t.Fatal(e)
	}
	current := loaded.Configuration
	refs := current.LevelSensor.References
	if refs == nil {
		t.Fatal("missing runtime references")
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	captureBody := func() any {
		return map[string]any{"session": session, "expected": current.Data, "references": refs, "operation": "empty"}
	}
	if w := post("level-capture", captureBody()); w.Code != 409 {
		t.Fatal("capture allowed on gas", w.Code, w.Body.String())
	}
	if e = c.SetFuel(ctx, session, "petrol"); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		c.mu.Lock()
		ready := len(c.history) > 0 && c.history[len(c.history)-1].LevelCapture
		c.mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no petrol samples")
		}
		time.Sleep(20 * time.Millisecond)
	}
	w := post("level-capture", captureBody())
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var captured changeoverApplied
	if e = json.Unmarshal(w.Body.Bytes(), &captured); e != nil {
		t.Fatal(e)
	}
	newRefs := captured.Configuration.LevelSensor.References
	if newRefs == nil || newRefs.Empty != 120 || newRefs.Full != refs.Full {
		t.Fatal("wrong endpoint", newRefs)
	}
	path := filepath.Join(c.options.ExportDir, captured.Backup)
	backup, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	side, e := os.ReadFile(path + ".level.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		SHA256     string            `json:"sha256"`
		References config.LevelRange `json:"references"`
		Simulated  bool              `json:"simulated"`
	}
	if e = json.Unmarshal(side, &evidence); e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(backup)
	if evidence.SHA256 != hex.EncodeToString(sum[:]) || evidence.References != *refs || !evidence.Simulated {
		t.Fatal("incomplete reference backup", evidence)
	}
	target, e = config.EditLevelSensor(captured.Configuration.Data, config.LevelSensorEdit{Range: newRefs})
	if e != nil {
		t.Fatal(e)
	}
	w = post("compare", map[string]any{"session": session, "target": target, "level_range": newRefs})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var cmp configurationComparison
	json.Unmarshal(w.Body.Bytes(), &cmp)
	if cmp.LevelRange == nil || !cmp.Comparison.CanRestore || len(cmp.Comparison.Differences) < 2 {
		t.Fatal("missing reviewed clear", cmp.Comparison)
	}
	w = post("restore", map[string]any{"session": session, "expected": cmp.Current.Data, "target": target, "level_range": newRefs})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	fresh, e := c.InspectConfiguration(ctx, session)
	if e != nil {
		t.Fatal(e)
	}
	if fresh.LevelSensor.References == nil || *fresh.LevelSensor.References != (config.LevelRange{}) {
		t.Fatal("references not cleared", fresh.LevelSensor)
	}
	want, _ := config.CalculateLevelThresholds(4, *newRefs)
	for i, v := range want {
		if fresh.LevelSensor.Thresholds[i] != v {
			t.Fatal("threshold mismatch")
		}
	}
	for _, action := range c.State().Actions {
		b, _ := json.Marshal(action)
		if _, e = telemetry.RecordingAction(b); e != nil {
			t.Fatal("unreadable action", action.Operation, e)
		}
	}
	// Fresh review rejects stale references and mixed settings before any load.
	if _, e = c.CompareLevelRange(ctx, session, target, *newRefs); e == nil {
		t.Fatal("accepted stale references")
	}
}

func TestLevelReferenceSidecarRequiresOriginalStateAndExclusiveSave(t *testing.T) {
	c := testController(t)
	defer c.Close()
	back := config.Readback{Data: []byte("backup")}
	event := telemetry.ECUAction{Simulated: true}
	path := filepath.Join(c.options.ExportDir, "before.ml8")
	if e := c.saveLevelReferences(path, back, event); e == nil {
		t.Fatal("missing endpoint state accepted")
	}
	back.Reads = []config.ReadResult{{Query: config.Query{Record: 18, Row: -1, Column: -1}, Available: true, Data: []byte{0, 230}}}
	event.Simulated = false
	if e := c.saveLevelReferences(path, back, event); e == nil {
		t.Fatal("missing real serial accepted")
	}
	event.Parameters = []telemetry.Parameter{{Record: 0, Vector: true, Hex: "414542"}}
	if e := c.saveLevelReferences(path, back, event); e != nil {
		t.Fatal(e)
	}
	original, e := os.ReadFile(path + ".level.json")
	if e != nil {
		t.Fatal(e)
	}
	back.Reads[0].Data = []byte{55, 240}
	if e = c.saveLevelReferences(path, back, event); e == nil {
		t.Fatal("overwrote original runtime backup")
	}
	retained, _ := os.ReadFile(path + ".level.json")
	if !bytes.Equal(original, retained) {
		t.Fatal("original sidecar changed")
	}
}
