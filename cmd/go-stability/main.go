// Command go-stability reads and checks the stability contracts in a Go module.
package main

import (
	"os"

	"github.com/mikeschinkel/go-stability/cmd/go-stability/gostability"
)

func main() {
	os.Exit(gostability.RunCLI(os.Args[1:]))
}
