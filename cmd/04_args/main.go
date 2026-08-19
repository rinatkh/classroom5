package main

import (
	"fmt"
	"os"

	"github.com/rinatkh/classroom5/internal/cliargs"
)

func main() {
	if err := cliargs.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
