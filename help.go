package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func interactiveHelp(args []string) bool {
	// The flag package also calls Usage after parse errors.
	if len(args) != 1 || (args[0] != "--help" && args[0] != "-h") {
		return false
	}
	if os.Getenv("TERM") == "dumb" || os.Getenv("NO_COLOR") != "" {
		return false
	}
	return terminalWidth(os.Stderr) >= 80 && terminalWidth(os.Stdout) > 0
}

func printHelp(flags *flag.FlagSet) {
	out := flags.Output()
	accent := "\x1b[35m"
	_, bg, _ := strings.Cut(os.Getenv("COLORFGBG"), ";")
	switch bg {
	case "0", "8":
		accent = "\x1b[38;2;255;133;180m"
	case "7", "15":
		accent = "\x1b[38;2;173;0;68m"
	}
	const reset = "\x1b[0m"
	fmt.Fprintf(out, `%[1]s██  ██  ██%[2]s   Synod   /  LRT
%[1]s██▄▄██▄▄██%[2]s   Share model preferences across coding agents.
%[1]s▀▀▀▀██▀▀▀▀%[2]s
%[1]s    ██%[2]s       synod [--config <path>] [--compact]

%[1]sCOMMANDS%[2]s
  config path      Print the selected configuration path
  reload           Validate the configuration and signal running servers
  version          Show the build version
  update           Update a managed installation
  cleanup          Remove inactive backups

%[1]sOPTIONS%[2]s
`, accent, reset)
	flags.PrintDefaults()
	fmt.Fprintf(out, "\n%sEXAMPLE%s\n  synod config path --config ./team.toml\n", accent, reset)
}
