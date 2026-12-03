package engine_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lumiocraft/classload/internal/engine"
	"github.com/lumiocraft/classload/internal/httpx"
	"github.com/lumiocraft/classload/internal/proto"
	"github.com/lumiocraft/classload/internal/safety"
	"github.com/lumiocraft/classload/internal/spec"
)

func runProto(t *testing.T, h2server bool, wantH2 bool) *engine.Result {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	srv.EnableHTTP2 = h2server
	srv.StartTLS()
	defer srv.Close()
	test := &spec.Test{Name: "t", Target: spec.Target{BaseURL: srv.URL, HTTP2: wantH2},
		Scenarios: []spec.Scenario{{Name: "s",
			Workload: spec.Workload{Model: "closed", VUs: 1, Duration: spec.Duration(500 * time.Millisecond)},
			Steps:    []spec.Step{{Name: "a", HTTP: &spec.HTTPStep{Method: "GET", Path: "/"}}}}}}
	hx := httpx.New(httpx.Options{KeepAlive: true, HTTP2: wantH2, InsecureSkipVerify: true})
	res, err := engine.Run(context.Background(), engine.Config{Test: test, Options: safety.Options{},
		Transports: map[string]proto.Transport{"http": hx}})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// A server that only speaks HTTP/1.1 must not pass silently when the test asked for h2.
func TestH2RequestedButHTTP1Negotiated(t *testing.T) {
	res := runProto(t, false, true)
	if res.Protos["HTTP/1.1"] == 0 || res.Protos["HTTP/2.0"] != 0 {
		t.Fatalf("protos = %v, want only HTTP/1.1", res.Protos)
	}
	if w := engine.H2Warning(res); !strings.Contains(w, "did not use HTTP/2") {
		t.Fatalf("warning = %q", w)
	}
}

func TestH2NegotiatedNoWarning(t *testing.T) {
	res := runProto(t, true, true)
	if res.Protos["HTTP/2.0"] == 0 || res.Protos["HTTP/1.1"] != 0 {
		t.Fatalf("protos = %v, want only HTTP/2.0", res.Protos)
	}
	if w := engine.H2Warning(res); w != "" {
		t.Fatalf("unexpected warning %q", w)
	}
}

func TestNoH2WarningWhenNotRequested(t *testing.T) {
	if w := engine.H2Warning(runProto(t, false, false)); w != "" {
		t.Fatalf("unexpected warning %q", w)
	}
}
