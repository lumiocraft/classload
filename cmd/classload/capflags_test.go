package main

import (
	"flag"
	"io"
	"strings"
	"testing"
)

func TestCapFlagsRefuseNonPositive(t *testing.T) {
	for _, a := range [][]string{{"--max-vus", "0"}, {"--max-rps", "-1"}, {"--max-time", "-1s"}, {"--max-rate", "0"}} {
		fs := flag.NewFlagSet("x", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		var sf safetyFlags
		sf.register(fs)
		if err := fs.Parse(a); err != nil {
			t.Fatal(err)
		}
		if _, err := sf.options(); err == nil || !strings.Contains(err.Error(), "greater than zero") {
			t.Errorf("%v: want a greater-than-zero error, got %v", a, err)
		}
	}
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	var sf safetyFlags
	sf.register(fs)
	_ = fs.Parse([]string{"--max-vus", "2000"})
	if _, err := sf.options(); err != nil {
		t.Errorf("a positive cap must pass: %v", err)
	}
}
