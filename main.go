package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The release build sets version with -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	args := os.Args[1:]
	var compact, configured bool
	action := func(path string) error { return serve(path, compact, !configured) }
	name := "synod"
	if len(args) > 0 {
		switch args[0] {
		case "config":
			if len(args) < 2 || args[1] != "path" {
				fmt.Fprintln(os.Stderr, "usage: synod config path [--config <path>]")
				os.Exit(2)
			}
			args = args[2:]
			action = printConfigPath
			name = "synod config path"
		case "reload":
			args = args[1:]
			action = reload
			name = "synod reload"
		case "version", "update", "cleanup":
			if len(args) != 1 {
				fmt.Fprintf(os.Stderr, "usage: synod %s\n", args[0])
				os.Exit(2)
			}
			if err := maintain(args[0]); err != nil {
				fmt.Fprintf(os.Stderr, "synod %s: %v\n", args[0], err)
				os.Exit(1)
			}
			return
		}
	}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.Usage = func() {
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
			return
		}
		os.Exit(2)
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "synod: unexpected positional arguments (use --config <path>)")
		os.Exit(2)
	}
	flags.Visit(func(option *flag.Flag) {
		configured = configured || option.Name == "config"
	})
	if !configured {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "synod: find home directory for the default configuration: %v (use --config <path>)\n", err)
			os.Exit(1)
		}
		*config = filepath.Join(home, ".config", "synod", "synod.toml")
	}

	if err := action(*config); err != nil {
		fmt.Fprintf(os.Stderr, "synod: %v\n", err)
		os.Exit(1)
	}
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

func serve(path string, compact, defaultConfig bool) error {
	// An existing marker predates this process; startup always reads the selected file.
	marker, _ := readReloadMarker(path + reloadSuffix)
	text, interval, err := loadSnapshot(path, nil, compact)
	if err != nil {
		return err
	}
	cache := catalogCache{path: path, text: text, marker: marker, compact: compact}
	description := "Read the configured roles and their ordered model preferences."
	if compact {
		description = "Read ordered role preferences. For rows use role_fields and preference_fields. choice_indices index choices from zero. Missing trailing fields are absent."
	}
	openWorld := false

	server := mcp.NewServer(&mcp.Implementation{Name: "synod", Version: version}, &mcp.ServerOptions{
		Instructions: "Before choosing a model for authorized delegation, call synod_roles once per session. Reuse the catalog until reload or restart. Respect explicit choices and client restrictions. Reading preferences never authorizes delegation.",
	})
	mcp.AddTool(server, &mcp.Tool{
		Name:        "synod_roles",
		Description: description,
		InputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
		},
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:  true,
			OpenWorldHint: &openWorld,
		},
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		text, err := cache.snapshot()
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, nil, nil
	})
	if stableVersion.MatchString(version) {
		if !defaultConfig {
			interval = 0
		}
		ctx, cancel := context.WithCancel(context.Background())
		var worker sync.WaitGroup
		worker.Go(func() { maintainAtStartup(ctx, interval) })
		// Cancel downloads before waiting for maintenance to release local resources.
		defer worker.Wait()
		defer cancel()
	}
	return server.Run(context.Background(), &mcp.StdioTransport{})
}
