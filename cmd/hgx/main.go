package main

import (
	"fmt"
	"os"

	"github.com/EternityPrince/hgx/internal/app"
	"github.com/EternityPrince/hgx/internal/cli"
)

func main() {
	command, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if err := app.Run(command, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
