package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestReportValidationAndScriptEscaping(t *testing.T) {
	var out bytes.Buffer
	if err := Write(&out, nil); err == nil {
		t.Fatal("accepted empty capture")
	}
	s := telemetry.Snapshot{Time: time.Unix(100, 0), Timebase: 2560, TimebaseSource: "</script><script>alert(1)</script>"}
	if err := Write(&out, []telemetry.Snapshot{s}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), s.TimebaseSource) {
		t.Fatal("unescaped script content")
	}
	if !strings.Contains(out.String(), "\\u003c/script\\u003e") {
		t.Fatal("missing escaped source")
	}
	if err := Write(&out, []telemetry.Snapshot{s, s}); err == nil {
		t.Fatal("accepted duplicate timestamps")
	}
}
