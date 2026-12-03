package ci

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// VerdictText is a one-message summary for chat webhooks and logs.
func VerdictText(s *Summary, res []Result, fnd []Finding) string {
	bad := 0
	var lines []string
	for _, r := range res {
		if !r.Pass {
			bad++
			lines = append(lines, fmt.Sprintf("- %s %s (actual %s)", r.Metric, r.Expr, trim(r.Actual)))
		}
	}
	for _, f := range fnd {
		if f.Regressed {
			bad++
			lines = append(lines, "- regression "+f.String())
		}
	}
	head := fmt.Sprintf("classload %q: PASSED (%d checks)", s.Name, len(res)+len(fnd))
	if bad > 0 {
		head = fmt.Sprintf("classload %q: FAILED (%d of %d checks)", s.Name, bad, len(res)+len(fnd))
	}
	return strings.Join(append([]string{head}, lines...), "\n")
}

// Notify POSTs {"text": ...} (Slack, Mattermost and Discord-compatible via
// "content" too) to a webhook. Only http(s) URLs are accepted.
func Notify(hook string, text string) error {
	u, err := url.Parse(hook)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("webhook must be an http(s) URL")
	}
	body, _ := json.Marshal(map[string]string{"text": text, "content": text})
	c := &http.Client{Timeout: 10 * time.Second}
	resp, err := c.Post(hook, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook answered %s", resp.Status)
	}
	return nil
}

// WritePrometheus writes the summary in Prometheus text exposition format
// (usable with the node_exporter textfile collector or a pushgateway).
func WritePrometheus(w io.Writer, s *Summary) error {
	names := s.names()
	sort.Strings(names)
	for _, n := range names {
		m := s.Metrics[n]
		bn, lk, lv, labeled := splitLabels(n)
		base, extra := "classload_"+sanitize(n), ""
		if labeled {
			base, extra = "classload_"+sanitize(bn), labelString(lk, lv)
		}
		for _, kv := range []struct {
			k string
			v float64
		}{{"count", m.Count}, {"rate", m.Rate}, {"min", m.Min}, {"max", m.Max}, {"avg", m.Avg}, {"p50", m.Med}, {"p90", m.P90}, {"p95", m.P95}, {"p99", m.P99}} {
			if _, err := fmt.Fprintf(w, "%s_%s{test=%q%s} %s\n", base, kv.k, s.Name, extra, trim(kv.v)); err != nil {
				return err
			}
		}
	}
	return nil
}

func sanitize(n string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			return r
		}
		return '_'
	}, n)
}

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
