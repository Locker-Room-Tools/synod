package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Locker-Room-Tools/synod/internal/catalog"
	"github.com/Locker-Room-Tools/synod/internal/server"
	"github.com/Locker-Room-Tools/synod/internal/update"
)

// Run executes the requested command and returns its process exit code.
func Run(args []string, version string) int {
	var compact, configured bool
	action := func(path string) error { return server.Run(path, version, compact, !configured) }
	name := "synod"
	if len(args) > 0 {
		switch args[0] {
		case "config":
			if len(args) < 2 || args[1] != "path" {
				fmt.Fprintln(os.Stderr, "usage: synod config path [--config <path>]")
				return 2
			}
			args = args[2:]
			action = printConfigPath
			name = "synod config path"
		case "reload":
			args = args[1:]
			action = catalog.Reload
			name = "synod reload"
		case "version", "update", "cleanup":
			if len(args) != 1 {
				fmt.Fprintf(os.Stderr, "usage: synod %s\n", args[0])
				return 2
			}
			if err := runCommand(args[0], version); err != nil {
				fmt.Fprintf(os.Stderr, "synod %s: %v\n", args[0], err)
				return 1
			}
			return 0
		}
	}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.Usage = func() {
		if name == "synod" && interactiveHelp(args) {
			printHelp(flags)
			return
		}
		usage := " [--config <path>]"
		if name == "synod" {
			usage += " [--compact]"
		}
		fmt.Fprintln(os.Stderr, "Usage: "+name+usage)
		if name == "synod" {
			fmt.Fprintln(os.Stderr, "Commands: config path [--config <path>], reload [--config <path>], version, update, cleanup")
		}
		flags.PrintDefaults()
	}
	config := flags.String("config", "", "TOML configuration path (default ~/.config/synod/synod.toml)")
	if name == "synod" {
		flags.BoolVar(&compact, "compact", false, "Adaptively encode role catalog responses")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "synod: unexpected positional arguments (use --config <path>)")
		return 2
	}
	flags.Visit(func(option *flag.Flag) {
		configured = configured || option.Name == "config"
	})
	if !configured {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "synod: find home directory for the default configuration: %v (use --config <path>)\n", err)
			return 1
		}
		*config = filepath.Join(home, ".config", "synod", "synod.toml")
	}

	if err := action(*config); err != nil {
		fmt.Fprintf(os.Stderr, "synod: %v\n", err)
		return 1
	}
	return 0
}

func printConfigPath(path string) error {
	if path == "" {
		return errors.New("empty configuration path")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	_, err = fmt.Println(absolute)
	return err
}

func runCommand(command, version string) error {
	switch command {
	case "version":
		fmt.Println(version)
	case "cleanup":
		removed, err := update.Cleanup()
		if err != nil {
			return err
		}
		fmt.Printf("Removed %d inactive Synod backup(s).\n", removed)
	case "update":
		latest, err := update.InstallLatest(version)
		if err != nil {
			return err
		}
		if latest == version {
			fmt.Printf("No newer release than %s is available.\n", version)
		} else {
			fmt.Printf("Updated Synod from %s to %s. Restart the MCP client to use the update.\n", version, latest)
		}
	}
	return nil
}
