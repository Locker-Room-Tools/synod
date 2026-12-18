package main

import (
	"os"

	"github.com/Locker-Room-Tools/synod/internal/cli"
)

// The release build sets version with -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], version))
}
