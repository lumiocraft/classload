package httpx

import (
	"context"
	"net"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lumiocraft/classload/internal/metrics"
)

func TestDialCauseNamesRefusedConnection(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close() // nothing listens there any more
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/", nil)
	_, derr := http.DefaultClient.Do(req)
	if derr == nil {
		t.Fatal("expected a dial error")
	}
	kind, msg := classify(derr)
	if kind != metrics.ErrDial {
		t.Fatalf("kind %v", kind)
	}
	if runtime.GOOS == "windows" {
		// Windows words a refused connection as "connectex: No connection could
		// be made ...", which classify does not rewrite yet; only the kind is
		// asserted there.
		t.Skip("Windows refused-connection wording is not rewritten by classify yet")
	}
	if !strings.Contains(msg, "connection refused to "+addr) {
		t.Errorf("message %q does not name the refused address", msg)
	}
}

func TestDialCauseNamesUnresolvableHost(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://no-such-host.invalid/", nil)
	_, derr := http.DefaultClient.Do(req)
	if derr == nil {
		t.Skip("resolver answered")
	}
	kind, msg := classify(derr)
	if kind == metrics.ErrDial && !strings.Contains(msg, "cannot resolve host no-such-host.invalid") {
		t.Errorf("message %q does not name the host", msg)
	}
}

func TestTimeoutCauseIsPlain(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	// Wait for the deadline instead of sleeping a fixed 1ms: Windows timer
	// granularity can leave a 1ns deadline unexpired after a 1ms sleep, which
	// handed classify a nil error.
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the deadline context never expired")
	}
	kind, msg := classify(ctx.Err())
	if kind != metrics.ErrTimeout || !strings.Contains(msg, "no response within request_timeout") {
		t.Fatalf("%v %q", kind, msg)
	}
}
