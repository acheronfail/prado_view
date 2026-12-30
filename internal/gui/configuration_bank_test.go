package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBankCorrectionDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.BankCorrection == nil || before.BankCorrection.Uniform != nil {
		t.Fatal("nonuniform demo bank missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/bank-correction", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post(map[string]any{"data": before.Data, "level": -3})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var target configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &target); e != nil || target.BankCorrection == nil || target.BankCorrection.Uniform == nil || *target.BankCorrection.Uniform != -3 || target.Session != "" {
		t.Fatal("invalid bank draft", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.BankCorrection == nil || fresh.BankCorrection.Values != before.BankCorrection.Values || len(c.State().Actions) != 0 {
		t.Fatal("staging changed ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, target.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("review blocked", e)
	}
	count := 0
	for _, d := range cmp.Comparison.Differences {
		if d.Section == "Iniezione" {
			count++
			if d.Label == d.Key || !d.Supported {
				t.Fatal("bank review missing")
			}
		}
	}
	if count != 11 {
		t.Fatal("lost changed points", count)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, target.Data)
	if e != nil || loaded.Configuration.BankCorrection == nil || loaded.Configuration.BankCorrection.Uniform == nil || *loaded.Configuration.BankCorrection.Uniform != -3 {
		t.Fatal("bank readback", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	bank, e := config.ReadBankCorrection(doc, nil)
	if e != nil || bank.Values != before.BankCorrection.Values {
		t.Fatal("original nonuniform curve lost", e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if e != nil || restored.Configuration.BankCorrection == nil || restored.Configuration.BankCorrection.Values != before.BankCorrection.Values {
		t.Fatal("original curve not restored", e)
	}
	for _, body := range []any{map[string]any{"data": before.Data}, map[string]any{"data": before.Data, "level": nil}, map[string]any{"data": before.Data, "level": -21}, map[string]any{"data": before.Data, "level": 21}, map[string]any{"data": before.Data, "level": 1.5}, map[string]any{"data": before.Data, "level": 1, "unknown": true}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid bank edit accepted", w.Code, w.Body.String())
		}
	}
}
