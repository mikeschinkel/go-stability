// Command gostab reads and lints the stability contracts in a Go module.
package main

import (
	"os"

	"github.com/mikeschinkel/go-stability/cmd/gostab/stabcmds"
)

func main() {
	os.Exit(stabcmds.RunCLI(os.Args[1:]))
}
