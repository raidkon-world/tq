package main

import (
	"os"

	"github.com/raidkon-world/tq/internal/cli"
)

var exit = os.Exit

func main() {
	exit(cli.Run(os.Args[1:], cli.Runtime{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Args0:  os.Args[0],
	}))
}
