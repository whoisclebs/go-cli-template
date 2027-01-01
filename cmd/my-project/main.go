// Command my-project greets people. Replace this example with your program.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
)

// version is set by GoReleaser.
var version string

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run returns the exit status: 0 for success, 1 for a failure and 2 for wrong usage.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("my-project", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage: my-project [options] NAME\n\nOptions:")
		flags.PrintDefaults()
	}
	loud := flags.Bool("loud", false, "greet in capital letters")
	showVersion := flags.Bool("version", false, "print the version")

	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	if *showVersion {
		return write(stdout, stderr, "my-project "+currentVersion())
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}

	greeting := "Hello, " + flags.Arg(0) + "!"
	if *loud {
		greeting = strings.ToUpper(greeting)
	}
	return write(stdout, stderr, greeting)
}

func write(stdout, stderr io.Writer, line string) int {
	if _, err := fmt.Fprintln(stdout, line); err != nil {
		_, _ = fmt.Fprintln(stderr, "my-project:", err)
		return 1
	}
	return 0
}

// currentVersion falls back to the module version, which `go install` records.
func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
