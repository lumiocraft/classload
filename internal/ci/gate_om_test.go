package ci

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGateOpenMetrics(t *testing.T) {
	d := t.TempDir()
	sum := filepath.Join(d, "s.json")
	os.WriteFile(sum, []byte(`{"name":"demo","duration_s":2,"metrics":{"http_req_duration":{"count":10,"p95":5}}}`), 0o644)
	out := filepath.Join(d, "om.txt")
	var so, se bytes.Buffer
	if code := Gate([]string{"--summary", sum, "--threshold", "http_req_duration:p(95)<500", "--openmetrics", out}, &so, &se); code != 0 {
		t.Fatalf("code %d: %s %s", code, so.String(), se.String())
	}
	b, _ := os.ReadFile(out)
	if !strings.Contains(string(b), `passed="true"`) || !strings.Contains(string(b), "# EOF") {
		t.Errorf("unexpected output:\n%s", b)
	}
}
