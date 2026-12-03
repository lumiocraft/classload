package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

// welcome is what a person sees when the program is started with no arguments,
// which is what happens when the .exe is double-clicked in Explorer.
const welcome = `classload - load and stress testing for systems you own

This is a command-line tool. Double-clicking it only flashes this window: it
needs a command. Open a terminal in this folder and run one of these:

  classload serve                    live dashboard; it prints the address to open
  classload mock                     a local target, in its own window
  classload run examples/local.yaml  a short demo test against that target
  classload --help                   every command, with flags

Only test systems you own or have written permission to test.
`

// printWelcome writes the no-argument banner.
func printWelcome(w io.Writer) {
	fmt.Fprint(w, welcome)
}

// pauseIfConsole waits for Enter when standard input is a console, so a
// double-clicked window stays open long enough to read. When the input is a
// pipe or a file (CI, scripts) it returns at once and reads nothing.
func pauseIfConsole(f *os.File) {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return
	}
	fmt.Print("\nPress Enter to close this window. ")
	_, _ = bufio.NewReader(f).ReadString('\n')
}
