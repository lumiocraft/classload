package ci

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrometheusUsesLabels(t *testing.T) {
	s := &Summary{Name: "t", Metrics: map[string]Metric{"http_req_duration{scenario:a,step:b}": {P95: 3}, "http_req_duration": {P95: 2}, "odd{noequals}": {P95: 1}}}
	var b bytes.Buffer
	if err := WritePrometheus(&b, s); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, `classload_http_req_duration_p95{test="t",scenario="a",step="b"} 3`) {
		t.Errorf("labels missing:\n%s", out)
	}
	if !strings.Contains(out, `classload_http_req_duration_p95{test="t"} 2`) {
		t.Errorf("unlabeled series changed:\n%s", out)
	}
	if !strings.Contains(out, "classload_odd_noequals__p95") {
		t.Errorf("unparsable key must keep the flattened name:\n%s", out)
	}
}
