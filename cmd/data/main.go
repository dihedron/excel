package main

import (
	"fmt"
	"os"

	"github.com/dihedron/excel/cmd/data/command"
	"github.com/dihedron/excel/cmd/data/command/input"
	"github.com/jessevdk/go-flags"
)

func main() {
	defer cleanup()

	input.WithDefaultConverters()

	options := command.Commands{}
	if _, err := flags.NewParser(&options, flags.Default).Parse(); err != nil {
		switch flagsErr := err.(type) {
		case flags.ErrorType:
			if flagsErr == flags.ErrHelp {
				os.Exit(0)
			}
			os.Exit(1)
		case *flags.Error:
			fmt.Fprintf(os.Stderr, "error: %s (%T)\n", err, err)
			os.Exit(1)
		default:
			os.Exit(1)
		}
	}
}
