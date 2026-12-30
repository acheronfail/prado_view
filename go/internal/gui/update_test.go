package gui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdateRequiresIdleController(t *testing.T) {
	for name, c := range map[string]*Controller{
		"closing":    {closed: true},
		"connecting": {state: State{Status: "connecting"}},
		"live":       {state: State{Status: "live"}},
		"stopping":   {state: State{Status: "stopping"}},
		"recording":  {recording: &recordingFile{}},
		"obd only":   {obdCancel: func() {}},
		"ecu owner":  {cancel: func() {}},
	} {
		if c.updateIdleLocked() {
			t.Errorf("allowed update during %s", name)
		}
	}
	if !(&Controller{}).updateIdleLocked() {
		t.Fatal("idle controller cannot update")
	}
}

func TestUpdateInstallNeedsCheckedRelease(t *testing.T) {
	for _, u := range []*DesktopUpdates{nil, {}} {
		mux := http.NewServeMux()
		updateRoutes(mux, &Controller{options: Options{Updates: u}})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/updates/install/1.0.0", nil))
		want := http.StatusConflict
		if u == nil {
			want = http.StatusNotFound
		}
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
	}
}
