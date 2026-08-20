package main

import (
	"fmt"
	"os"

	"example.com/archive-curation-lab/internal/cli"
)

func main() {
	if err := cli.Run(os.Args, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
