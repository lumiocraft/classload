package report

import (
	"bytes"
	"strings"
	"testing"
)

func TestOpenMetricsLabelsAndSingleType(t *testing.T) {
	doc := &RunDoc{Metrics: map[string]Metric{"http_req_duration": {P95: 2}, "http_req_duration{scenario:a,step:b}": {P95: 3}}}
	var b bytes.Buffer
	if err := (OpenMetricsWriter{}).Write(&b, doc); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if strings.Count(out, "# TYPE classload_http_req_duration gauge") != 1 {
		t.Errorf("want exactly one TYPE line:\n%s", out)
	}
	if !strings.Contains(out, `stat="p95",run="",target="",scenario="a",step="b"`) {
		t.Errorf("labels missing:\n%s", out)
	}
}
