package safety

import (
	"strings"
	"testing"
)

func TestRedactTextDropsControlChars(t *testing.T) {
	got := RedactText("a\x1b[2J\x1b]0;x\x07b\u009bc\x7fd\ne\tf")
	if strings.ContainsAny(got, "\x1b\x07\u009b\x7f") {
		t.Fatalf("control characters survived: %q", got)
	}
	if !strings.Contains(got, "\n") || !strings.Contains(got, "\t") {
		t.Fatalf("newline and tab should stay: %q", got)
	}
}
