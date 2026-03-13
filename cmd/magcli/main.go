// Package main is the entrypoint for the magcli binary.
package main

import (
	"fmt"
	"os"

	"github.com/khoanguyen/magcli/internal/cli"
)

func main() {
	state := cli.NewState()
	root := cli.NewRootCmd(state)

	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
