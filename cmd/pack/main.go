package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// Exit codes of run.
const (
	exitOK       = 0
	exitFailure  = 1 // the release files could not be made
	exitBadUsage = 2 // the command line was wrong
)

// run packs what args name, with the licence files of the working folder, and
// prints the path of each file it wrote.
func run(args []string, stdout, stderr io.Writer) int {
	req := request{Root: "."}
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&req.Program, "program", "", "the built server program, for Windows on amd64")
	fs.StringVar(&req.Version, "version", "", "the version the program was built with, without a v")
	fs.StringVar(&req.Out, "out", "", "the folder to write the release files into; made when it does not exist")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitBadUsage
	}
	if fs.NArg() > 0 || req.Program == "" || req.Version == "" || req.Out == "" {
		fmt.Fprintln(stderr, "pack: give --program, --version and --out, and nothing else")
		return exitBadUsage
	}

	written, err := pack(req)
	if err != nil {
		fmt.Fprintf(stderr, "pack: %v\n", err)
		return exitFailure
	}
	for _, path := range written {
		fmt.Fprintln(stdout, path)
	}
	return exitOK
}
