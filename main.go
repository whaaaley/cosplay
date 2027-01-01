// Cosplay checks programs for front ends.
package main

import (
	"os"

	"github.com/whaaaley/cosplay/src/command"
)

func main() { os.Exit(command.Run(".", os.Args[1:], os.Stdout, os.Stderr)) }
