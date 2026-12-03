package grpcx

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestNameReflFailureWrapsAClosedStream(t *testing.T) {
	err := nameReflFailure(io.EOF)
	if err == nil || !strings.Contains(err.Error(), "reflection") {
		t.Fatalf("a closed reflection stream must name reflection: %v", err)
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("the underlying cause must survive: %v", err)
	}
	if nameReflFailure(nil) != nil {
		t.Fatal("no error must stay no error")
	}
}
