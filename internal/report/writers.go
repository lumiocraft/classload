package report

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Writers are the built-in report formats, keyed by Writer.Name().
func Writers() []Writer {
	return []Writer{HTMLWriter{}, JSONWriter{}, CSVWriter{}, JUnitWriter{}, OpenMetricsWriter{}}
}

// WriterByName picks a writer, or nil for an unknown name.
func WriterByName(name string) Writer {
	for _, w := range Writers() {
		if w.Name() == name {
			return w
		}
	}
	return nil
}

// --- JSON ---

// JSONWriter writes the whole RunDoc.
type JSONWriter struct{}

func (JSONWriter) Name() string { return "json" }
func (JSONWriter) Ext() string  { return "json" }
func (JSONWriter) Write(w io.Writer, doc *RunDoc) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(doc)
}

// --- CSV ---

// CSVWriter writes a summary section followed by the time series.
type CSVWriter struct{}

func (CSVWriter) Name() string { return "csv" }
func (CSVWriter) Ext() string  { return "csv" }
func (CSVWriter) Write(w io.Writer, doc *RunDoc) error {
	c := csv.NewWriter(w)
	write := func(row ...string) error { return c.Write(row) }
	if err := write("metric", "value"); err != nil {
		return err
	}
	rows := [][2]string{
		{"name", doc.Meta.Name},
		{"target", doc.Meta.Target},
		{"started", doc.Meta.Started},
		{"duration_s", strconv.FormatFloat(doc.Meta.DurationSec, 'f', 1, 64)},
		{"state", doc.Meta.State},
		{"passed", strconv.FormatBool(doc.Meta.Passed)},
	}
	for _, m := range SortedKeys(doc.Metrics) {
		v := doc.Metrics[m]
		rows = append(rows,
			[2]string{m + ".count", strconv.FormatFloat(v.Count, 'f', 0, 64)},
			[2]string{m + ".rate", strconv.FormatFloat(v.Rate, 'f', 4, 64)},
			[2]string{m + ".med", strconv.FormatFloat(v.Med, 'f', 1, 64)},
			[2]string{m + ".p95", strconv.FormatFloat(v.P95, 'f', 1, 64)},
			[2]string{m + ".p99", strconv.FormatFloat(v.P99, 'f', 1, 64)},
		)
	}
	for _, kv := range rows {
		if err := write(kv[0], kv[1]); err != nil {
			return err
		}
	}
	if n := len(doc.Latency.Labels); n > 0 {
		if err := write(); err != nil {
			return err
		}
		if err := write("label", "rps", "vus"); err != nil {
			return err
		}
		for i := 0; i < n; i++ {
			rps, vus := "", ""
			if i < len(doc.RPS) {
				rps = strconv.FormatFloat(doc.RPS[i], 'f', 0, 64)
			}
			if i < len(doc.Latency.VUs) {
				vus = strconv.Itoa(doc.Latency.VUs[i])
			}
			if err := write(doc.Latency.Labels[i], rps, vus); err != nil {
				return err
			}
		}
	}
	c.Flush()
	return c.Error()
}

// SortedKeys sorts a map's keys for deterministic output.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

// --- JUnit ---

type junitSuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name      string      `xml:"name,attr"`
	Tests     int         `xml:"tests,attr"`
	Failures  int         `xml:"failures,attr"`
	Timestamp string      `xml:"timestamp,attr"`
	Time      string      `xml:"time,attr"`
	Cases     []junitCase `xml:"testcase"`
}

type junitCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// JUnitWriter renders thresholds as a JUnit suite for CI systems.
type JUnitWriter struct{}

func (JUnitWriter) Name() string { return "junit" }
func (JUnitWriter) Ext() string  { return "xml" }
func (JUnitWriter) Write(w io.Writer, doc *RunDoc) error {
	dur := strconv.FormatFloat(doc.Meta.DurationSec, 'f', 1, 64)
	cases := make([]junitCase, 0, len(doc.Thresholds)+1)
	failures := 0
	for _, t := range doc.Thresholds {
		c := junitCase{Name: t.Check, Classname: "classload.threshold", Time: dur}
		if !t.Pass {
			failures++
			c.Failure = &junitFailure{
				Message: fmt.Sprintf("%s: expected %s, got %s", t.Check, t.Expr, t.Actual),
				Text:    fmt.Sprintf("threshold %q failed: expected %s, observed %s (run %s)", t.Check, t.Expr, t.Actual, doc.Meta.Name),
			}
		}
		cases = append(cases, c)
	}
	if len(cases) == 0 {
		cases = append(cases, junitCase{Name: "run completed", Classname: "classload.run", Time: dur})
	}
	suites := junitSuites{
		Tests: len(cases), Failures: failures,
		Suites: []junitSuite{{
			Name: "classload " + doc.Meta.Name, Tests: len(cases), Failures: failures,
			Timestamp: doc.Meta.Started, Time: dur, Cases: cases,
		}},
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	e := xml.NewEncoder(w)
	e.Indent("", "  ")
	return e.Encode(suites)
}

// --- OpenMetrics ---

// OpenMetricsWriter renders the run summary in OpenMetrics text format.
type OpenMetricsWriter struct{}

func (OpenMetricsWriter) Name() string { return "openmetrics" }
func (OpenMetricsWriter) Ext() string  { return "txt" }
func (OpenMetricsWriter) Write(w io.Writer, doc *RunDoc) error {
	labels := fmt.Sprintf(`run=%q,target=%q`, doc.Meta.Name, doc.Meta.Target)
	var b strings.Builder
	fmt.Fprintf(&b, "# HELP classload_run_info Run metadata.\n# TYPE classload_run_info gauge\nclassload_run_info{version=%q,state=%q,passed=%q,%s} 1\n",
		doc.Meta.Version, doc.Meta.State, strconv.FormatBool(doc.Meta.Passed), labels)
	seenType := map[string]bool{}
	keys := SortedKeys(doc.Metrics)
	// Keep every family contiguous: order by flattened base name, then key.
	base := func(k string) string {
		if bn, _, _, ok := splitLabels(k); ok {
			return sanitizeMetric(bn)
		}
		return sanitizeMetric(k)
	}
	sort.SliceStable(keys, func(i, j int) bool { return base(keys[i]) < base(keys[j]) })
	for _, m := range keys {
		v := doc.Metrics[m]
		name := "classload_" + sanitizeMetric(m)
		ml := labels
		if bn, lk, lv, ok := splitLabels(m); ok {
			name = "classload_" + sanitizeMetric(bn)
			ml = labels + labelString(lk, lv)
		}
		if !seenType[name] {
			seenType[name] = true
			fmt.Fprintf(&b, "# TYPE %s gauge\n", name)
		}
		fmt.Fprintf(&b, "%s{stat=\"count\",%s} %s\n", name, ml, ff(v.Count))
		fmt.Fprintf(&b, "%s{stat=\"rate\",%s} %s\n", name, ml, ff(v.Rate))
		for _, q := range []struct {
			name string
			val  float64
		}{
			{"min", v.Min}, {"avg", v.Avg}, {"med", v.Med}, {"p90", v.P90},
			{"p95", v.P95}, {"p99", v.P99}, {"p99_9", v.P999}, {"max", v.Max},
		} {
			fmt.Fprintf(&b, "%s{stat=%q,%s} %s\n", name, q.name, ml, ff(q.val))
		}
	}
	failed := 0
	for _, t := range doc.Thresholds {
		if !t.Pass {
			failed++
		}
	}
	fmt.Fprintf(&b, "# HELP classload_thresholds_failed Thresholds that did not pass.\n# TYPE classload_thresholds_failed gauge\nclassload_thresholds_failed{%s} %d\n", labels, failed)
	fmt.Fprintf(&b, "# EOF\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func sanitizeMetric(m string) string {
	var b strings.Builder
	for _, c := range m {
		switch {
		case c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_':
			b.WriteRune(c)
		case c >= 'A' && c <= 'Z':
			b.WriteRune(c + 32)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

func ff(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// splitLabels turns a metric key such as `http_req_duration{scenario:a,step:b}`
// into its base name and label pairs. A key it cannot parse cleanly (no
// braces, a piece without key:value, an odd key) returns ok=false so the caller
// keeps the old flattened-name behaviour instead of guessing.
func splitLabels(key string) (base string, keys, vals []string, ok bool) {
	i := strings.IndexByte(key, '{')
	if i < 0 || !strings.HasSuffix(key, "}") {
		return key, nil, nil, false
	}
	base = key[:i]
	for _, p := range strings.Split(key[i+1:len(key)-1], ",") {
		k, v, found := strings.Cut(p, ":")
		if !found || k == "" {
			return key, nil, nil, false
		}
		for _, c := range k {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
				return key, nil, nil, false
			}
		}
		keys, vals = append(keys, k), append(vals, v)
	}
	return base, keys, vals, true
}

func labelString(keys, vals []string) string {
	var b strings.Builder
	for i := range keys {
		fmt.Fprintf(&b, ",%s=%q", keys[i], vals[i])
	}
	return b.String()
}
