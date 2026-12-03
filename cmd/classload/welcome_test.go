package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWelcomeNamesTheThreeWaysIn(t *testing.T) {
	var b bytes.Buffer
	printWelcome(&b)
	out := b.String()
	for _, want := range []string{"classload serve", "classload mock", "classload run examples/local.yaml", "classload --help", "command-line tool"} {
		if !strings.Contains(out, want) {
			t.Errorf("welcome does not mention %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Error("welcome must not carry terminal escape codes")
	}
}

func TestPauseIfConsoleDoesNotWaitOnAFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(p, []byte("not a console\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	done := make(chan struct{})
	go func() { pauseIfConsole(f); close(done) }()
	<-done // returns immediately; a console-only pause would block here
}
